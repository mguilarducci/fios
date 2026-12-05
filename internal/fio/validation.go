package fio

import (
	"errors"
	"fmt"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
)

// rule names a broken rule: the struct field and the tag it failed.
type rule struct {
	field string
	tag   string
}

var (
	// sentinels maps each rule to the sentinel error that reports it.
	sentinels = map[rule]error{
		{field: "ID", tag: "required"}:       ErrEmptyID,
		{field: "Number", tag: "gte"}:        ErrInvalidNumber,
		{field: "Title", tag: "notblank"}:    ErrBlankTitle,
		{field: "Priority", tag: "priority"}: ErrInvalidPriority,
		{field: "Status", tag: "status"}:     ErrInvalidStatus,
		{field: "Phase", tag: "phase"}:       ErrInvalidPhase,
		{field: "Phase", tag: "in_status"}:   ErrPhaseNotInStatus,
		{field: "AuthorID", tag: "required"}: ErrEmptyAuthorID,
	}

	// tags maps each custom tag name to the function that checks it.
	tags = map[string]validator.Func{
		"notblank":  validators.NotBlank,
		"priority":  isValidPriority,
		"status":    isValidStatus,
		"phase":     isValidPhase,
		"in_status": isPhaseInStatus,
	}

	// validate is the package's validator instance, with every tag in tags
	// registered.
	validate = newValidator()
)

// newValidator creates a validator instance and registers every tag in tags.
// It panics if a registration fails.
func newValidator() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())

	for tag, fn := range tags {
		if err := v.RegisterValidation(tag, fn); err != nil {
			//nolint:forbidigo // ADR 0002: a failed registration is a programming error and stops the program at initialization.
			panic(fmt.Sprintf("fio: register validation tag %q: %v", tag, err))
		}
	}

	return v
}

// isValidPriority checks the priority tag: the field is a Priority that
// [Priority.IsValid] accepts.
func isValidPriority(fl validator.FieldLevel) bool {
	p, ok := fl.Field().Interface().(Priority)

	return ok && p.IsValid()
}

// isValidStatus checks the status tag: the field is a Status that
// [Status.IsValid] accepts.
func isValidStatus(fl validator.FieldLevel) bool {
	s, ok := fl.Field().Interface().(Status)

	return ok && s.IsValid()
}

// isValidPhase checks the phase tag: the field is a Phase that
// [Phase.IsValid] accepts.
func isValidPhase(fl validator.FieldLevel) bool {
	p, ok := fl.Field().Interface().(Phase)

	return ok && p.IsValid()
}

// isPhaseInStatus checks the in_status tag: the field is a Phase that belongs,
// by [Phase.Status], to the Status in the field named by the tag's parameter.
// It passes when that Status is unknown, since the status tag already reports
// it.
func isPhaseInStatus(fl validator.FieldLevel) bool {
	p, ok := fl.Field().Interface().(Phase)
	if !ok {
		return false
	}

	field, _, _, found := fl.GetStructFieldOK2()
	if !found {
		return false
	}

	s, ok := field.Interface().(Status)
	if !ok {
		return false
	}

	return !s.IsValid() || p.Status() == s
}

// Validate reports every rule the Fio breaks, joined with [errors.Join], or nil
// when it breaks none. Each broken rule is reported by its sentinel error, or
// by [ErrInvalid] wrapping the original error when it has none.
//
//nolint:gocritic // hugeParam: a value receiver keeps Validate callable on any Fio, and the copy is cheap next to validation.
func (f Fio) Validate() error {
	err := validate.Struct(f)
	if err == nil {
		return nil
	}

	// Struct only returns another error type for a non-struct argument; it is
	// still reported as ErrInvalid so no bare library error reaches callers.
	var fieldErrs validator.ValidationErrors
	if !errors.As(err, &fieldErrs) {
		return fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	errs := make([]error, 0, len(fieldErrs))
	for _, fe := range fieldErrs {
		errs = append(errs, sentinelFor(fe))
	}

	return errors.Join(errs...)
}

// sentinelFor translates a field error into the sentinel for its field and tag.
func sentinelFor(fe validator.FieldError) error {
	if sentinel, ok := sentinels[rule{field: fe.StructField(), tag: fe.Tag()}]; ok {
		return sentinel
	}

	return fmt.Errorf("%w: %w", ErrInvalid, fe)
}
