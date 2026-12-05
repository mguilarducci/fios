package fio

import (
	"errors"
)

// Sentinel errors reported by [Fio.Validate]. Match them with [errors.Is].
var (
	// ErrInvalid reports a broken rule that has no sentinel of its own. It
	// wraps the original error.
	ErrInvalid = errors.New("fio: invalid")

	// ErrEmptyID reports a Fio without an ID.
	ErrEmptyID = errors.New("fio: empty ID")
)
