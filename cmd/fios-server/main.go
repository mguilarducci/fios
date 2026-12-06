// Command fios-server runs the fios API server.
package main

import (
	"context"
	"io"
	"os"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// main only calls run. Everything else, every deferred call included, lives
// in run or the functions it calls, so deferred work always runs. Once run can
// fail, main exits with status 1 on its error, which run will have logged.
func main() {
	run(os.Stderr)
}

// run logs to out through a production logger and serves until the process
// receives SIGINT or SIGTERM.
func run(out io.Writer) {
	logger := newLogger(out)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serve(ctx, logger)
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

// serve logs that the server started, blocks until ctx is done, then logs
// that it stopped.
func serve(ctx context.Context, logger *zap.Logger) {
	logger.Info("fios-server started")

	<-ctx.Done()

	logger.Info("fios-server stopped")
}
