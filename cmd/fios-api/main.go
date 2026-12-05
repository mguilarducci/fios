// Command fios-api runs the fios API server.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// main is the single exit point of the process: it exits with status 1 when
// run returns an error. run has already logged that error, so main prints
// nothing. Everything else, every deferred call included, lives in run or
// the functions it calls, so deferred work always runs.
func main() {
	if err := run(os.Stderr); err != nil {
		os.Exit(1)
	}
}

// options returns the fx options of the production application. It is the
// single place where providers are added. It supplies logger to the graph
// and routes fx's own events through it at debug level; fx's error events
// keep the error level.
func options(logger *zap.Logger) fx.Option {
	return fx.Options(
		fx.Supply(logger),
		fx.WithLogger(func(l *zap.Logger) fxevent.Logger {
			el := &fxevent.ZapLogger{Logger: l}
			el.UseLogLevel(zapcore.DebugLevel)

			return el
		}),
	)
}

// run logs to out through a production logger, builds the application from
// the production options plus extra, then serves it. A start or stop error is
// logged once and returned. extra is for tests only; production providers go
// in options.
func run(out io.Writer, extra ...fx.Option) error {
	logger := newLogger(out)

	if err := serve(logger, extra...); err != nil {
		logger.Error("fios-api failed", zap.Error(err))
		return err
	}

	return nil
}

// newLogger returns zap's production logger writing to w: JSON lines at info
// level and above, with caller and stack traces at error level, changed to
// ISO 8601 timestamps and no sampling. Writes go straight to w, unbuffered,
// so the logger needs no Sync. zap's own internal errors (a failed write or
// caller lookup) also go to w, as plain text: the one exception to the JSON
// stream, kept so that such a failure is still visible.
func newLogger(w io.Writer) *zap.Logger {
	cfg := zap.NewProductionConfig()
	cfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder

	sink := zapcore.Lock(zapcore.AddSync(w))
	core := zapcore.NewCore(zapcore.NewJSONEncoder(cfg.EncoderConfig), sink, cfg.Level)

	return zap.New(core,
		zap.ErrorOutput(sink),
		zap.AddCaller(),
		zap.AddStacktrace(zapcore.ErrorLevel),
	)
}

// serve builds the application from the production options plus extra, then
// starts it, waits until it is asked to stop (SIGINT, SIGTERM or fx's
// Shutdowner) and stops it, with fx's start and stop timeouts bounding each
// step.
func serve(logger *zap.Logger, extra ...fx.Option) error {
	app := fx.New(options(logger), fx.Options(extra...))

	// fx listens for SIGINT and SIGTERM only once Done is called. Calling it
	// before Start means a signal received during start is delivered once
	// start succeeds, instead of killing the process before stop hooks and
	// deferred cleanup run.
	done := app.Done()

	startCtx, cancelStart := context.WithTimeout(context.Background(), app.StartTimeout())
	defer cancelStart()

	if err := app.Start(startCtx); err != nil {
		startErr := fmt.Errorf("start: %w", err)

		// After a start timeout the start keeps running in fx, so nothing is
		// stopped: stopping would tear down hooks under the one still
		// starting. The hooks that started are left running and the process
		// exits, which also ends signal handling.
		if startCtx.Err() != nil {
			return startErr
		}

		// When a start hook returns an error, fx has already stopped the hooks
		// that had started, so stop only releases the signal handling that
		// Done registered. A signal received during start is dropped.
		return errors.Join(startErr, stop(app))
	}

	logger.Info("fios-api started")

	<-done

	if err := stop(app); err != nil {
		return err
	}

	logger.Info("fios-api stopped")

	return nil
}

// stop stops app with a context bounded by fx's stop timeout.
func stop(app *fx.App) error {
	ctx, cancel := context.WithTimeout(context.Background(), app.StopTimeout())
	defer cancel()

	if err := app.Stop(ctx); err != nil {
		return fmt.Errorf("stop: %w", err)
	}

	return nil
}
