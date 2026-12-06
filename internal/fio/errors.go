package fio

import (
	"errors"
)

// validationError is a validation sentinel: it reports its own message and
// unwraps to [ErrValidation].
type validationError struct {
	msg string
}

// Sentinel errors reported by [Fio.Validate]. Match them with [errors.Is].
var (
	// ErrValidation is the common ancestor of every sentinel below:
	// errors.Is(err, ErrValidation) holds for any of them, alone or joined,
	// so a caller recognizes any validation failure with one check.
	ErrValidation = errors.New("fio: validation")

	// ErrInvalid reports a broken rule that has no sentinel of its own. It
	// wraps the original error.
	ErrInvalid = newValidationError("fio: invalid")

	// ErrEmptyID reports a Fio without an ID.
	ErrEmptyID = newValidationError("fio: empty ID")

	// ErrInvalidNumber reports a Fio whose Number is below one.
	ErrInvalidNumber = newValidationError("fio: invalid number")

	// ErrBlankTitle reports a Fio whose Title is empty or only whitespace.
	ErrBlankTitle = newValidationError("fio: blank title")

	// ErrInvalidPriority reports a Fio whose Priority is not one of the
	// defined Priorities.
	ErrInvalidPriority = newValidationError("fio: invalid priority")

	// ErrInvalidStatus reports a Fio whose Status is not one of the defined
	// Statuses.
	ErrInvalidStatus = newValidationError("fio: invalid status")

	// ErrInvalidPhase reports a Fio whose Phase is not one of the defined
	// Phases.
	ErrInvalidPhase = newValidationError("fio: invalid phase")

	// ErrPhaseNotInStatus reports a Fio whose Phase does not belong to its
	// Status.
	ErrPhaseNotInStatus = newValidationError("fio: phase not in status")

	// ErrEmptyAuthorID reports a Fio without an Author.
	ErrEmptyAuthorID = newValidationError("fio: empty author ID")
)

// newValidationError returns a validation sentinel with the message msg.
func newValidationError(msg string) error {
	return &validationError{msg: msg}
}

func (e *validationError) Error() string {
	return e.msg
}

// Unwrap returns [ErrValidation], so errors.Is matches it.
func (*validationError) Unwrap() error {
	return ErrValidation
}
