package main

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/fx"
)

func TestOptionsFormAValidGraph(t *testing.T) {
	t.Parallel()

	require.NoError(t, fx.ValidateApp(options()))
}

func TestRunReturnsNilAfterAShutdownRequest(t *testing.T) {
	t.Parallel()

	err := run(fx.Invoke(func(s fx.Shutdowner) error {
		return s.Shutdown()
	}))

	require.NoError(t, err)
}

func TestRunReturnsTheErrorOfAFailingStartHook(t *testing.T) {
	t.Parallel()

	errStart := errors.New("start failed")
	stops := 0

	err := run(fx.Invoke(func(lc fx.Lifecycle) {
		lc.Append(fx.Hook{
			OnStart: func(context.Context) error { return nil },
			OnStop:  func(context.Context) error { stops++; return nil },
		})
		lc.Append(fx.StartHook(func() error { return errStart }))
	}))

	require.ErrorIs(t, err, errStart)
	assert.Equal(t, 1, stops, "the hook that started is stopped once")
}

func TestRunReturnsTheErrorOfAFailingStopHook(t *testing.T) {
	t.Parallel()

	errStop := errors.New("stop failed")

	err := run(fx.Invoke(func(lc fx.Lifecycle, s fx.Shutdowner) error {
		lc.Append(fx.StopHook(func() error { return errStop }))
		return s.Shutdown()
	}))

	require.ErrorIs(t, err, errStop)
}
