package main

import (
	"errors"
	"testing"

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

	err := run(fx.Invoke(func(lc fx.Lifecycle) {
		lc.Append(fx.StartHook(func() error { return errStart }))
	}))

	require.ErrorIs(t, err, errStart)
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
