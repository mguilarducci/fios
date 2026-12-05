package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

// logLine is one line written by run, with the fields the tests check.
type logLine struct {
	Level string `json:"level"`
	Msg   string `json:"msg"`
	TS    string `json:"ts"`
	Error string `json:"error"`
}

// logLines parses every line of out as a JSON object, failing the test on
// any line that is not one.
func logLines(t *testing.T, out *bytes.Buffer) []logLine {
	t.Helper()

	var lines []logLine

	for raw := range strings.Lines(out.String()) {
		var line logLine
		require.NoError(t, json.Unmarshal([]byte(raw), &line), "line is not JSON: %q", raw)

		lines = append(lines, line)
	}

	return lines
}

// levelsOf returns the levels of the lines whose message is msg.
func levelsOf(lines []logLine, msg string) []string {
	var levels []string

	for _, line := range lines {
		if line.Msg == msg {
			levels = append(levels, line.Level)
		}
	}

	return levels
}

// assertFailureLoggedOnce checks that every line of out is JSON and that run
// logged want once, at error level, with want in the error field. fx's own
// error events carry their own messages and are not counted.
func assertFailureLoggedOnce(t *testing.T, out *bytes.Buffer, want error) {
	t.Helper()

	var failures []logLine

	for _, line := range logLines(t, out) {
		if line.Msg == "fios-api failed" {
			failures = append(failures, line)
		}
	}

	require.Len(t, failures, 1, "run logs its error once")
	assert.Equal(t, "error", failures[0].Level)
	assert.Contains(t, failures[0].Error, want.Error())
}

func TestOptionsFormAValidGraph(t *testing.T) {
	t.Parallel()

	require.NoError(t, fx.ValidateApp(options(zap.NewNop())))
}

func TestRunLogsStartAndStopAsJSONAfterAShutdownRequest(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	err := run(&out, fx.Invoke(func(l *zap.Logger, s fx.Shutdowner) error {
		l.Info("component ready")
		return s.Shutdown()
	}))

	require.NoError(t, err)

	lines := logLines(t, &out)
	msgs := make([]string, 0, len(lines))

	for _, line := range lines {
		msgs = append(msgs, line.Msg)
		assert.Equal(t, "info", line.Level, line.Msg)

		// zap's ISO 8601 encoder: milliseconds and a numeric zone offset.
		_, err := time.Parse("2006-01-02T15:04:05.000Z0700", line.TS)
		require.NoError(t, err, line.Msg)
	}

	// No fx event (provided, invoked, hook executed) appears at info level.
	assert.Equal(t, []string{"component ready", "fios-api started", "fios-api stopped"}, msgs)
}

func TestRunReturnsTheErrorOfAFailingStartHook(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	errStart := errors.New("start failed")
	stops := 0

	err := run(&out, fx.Invoke(func(lc fx.Lifecycle) {
		lc.Append(fx.Hook{
			OnStart: func(context.Context) error { return nil },
			OnStop:  func(context.Context) error { stops++; return nil },
		})
		lc.Append(fx.StartHook(func() error { return errStart }))
	}))

	require.ErrorIs(t, err, errStart)
	assert.Equal(t, 1, stops, "the hook that started is stopped once")
	assertFailureLoggedOnce(t, &out, errStart)
	assert.Contains(t, levelsOf(logLines(t, &out), "OnStart hook failed"), "error",
		"fx's own error event keeps the error level")
}

func TestRunReturnsTheErrorOfAFailingStopHook(t *testing.T) {
	t.Parallel()

	var out bytes.Buffer

	errStop := errors.New("stop failed")

	err := run(&out, fx.Invoke(func(lc fx.Lifecycle, s fx.Shutdowner) error {
		lc.Append(fx.StopHook(func() error { return errStop }))
		return s.Shutdown()
	}))

	require.ErrorIs(t, err, errStop)
	assertFailureLoggedOnce(t, &out, errStop)
}

func TestRunStopsNothingAfterAStartTimeout(t *testing.T) {
	t.Parallel()

	// The hung hook ignores its context, as a stuck component would, and is
	// released when the test ends.
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })

	var (
		started atomic.Bool
		stops   atomic.Int32
	)

	err := run(
		io.Discard,
		fx.StartTimeout(200*time.Millisecond),
		fx.Invoke(func(lc fx.Lifecycle) {
			lc.Append(fx.Hook{
				OnStart: func(context.Context) error { started.Store(true); return nil },
				OnStop:  func(context.Context) error { stops.Add(1); return nil },
			})
			lc.Append(fx.StartHook(func() { <-release }))
		}),
	)

	require.ErrorIs(t, err, context.DeadlineExceeded)
	require.True(t, started.Load(), "the first hook started before the timeout")
	assert.Zero(t, stops.Load(), "a hook that started is not stopped under a hook still starting")
}
