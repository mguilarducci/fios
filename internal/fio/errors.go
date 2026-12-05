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

	// ErrInvalidNumber reports a Fio whose Number is below one.
	ErrInvalidNumber = errors.New("fio: invalid number")

	// ErrBlankTitle reports a Fio whose Title is empty or only whitespace.
	ErrBlankTitle = errors.New("fio: blank title")

	// ErrInvalidPriority reports a Fio whose Priority is not one of the
	// defined Priorities.
	ErrInvalidPriority = errors.New("fio: invalid priority")

	// ErrInvalidStatus reports a Fio whose Status is not one of the defined
	// Statuses.
	ErrInvalidStatus = errors.New("fio: invalid status")

	// ErrInvalidPhase reports a Fio whose Phase is not one of the defined
	// Phases.
	ErrInvalidPhase = errors.New("fio: invalid phase")

	// ErrPhaseNotInStatus reports a Fio whose Phase does not belong to its
	// Status.
	ErrPhaseNotInStatus = errors.New("fio: phase not in status")

	// ErrEmptyAuthorID reports a Fio without an Author.
	ErrEmptyAuthorID = errors.New("fio: empty author ID")
)
