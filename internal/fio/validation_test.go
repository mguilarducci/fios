package fio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

const (
	someAuthorID = "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"
)

// validFio returns a Fio that breaks no rule. Every field is set, so a case
// that clears one actually changes it.
func validFio() fio.Fio {
	return fio.Fio{
		ID:       fio.ID(someID),
		Number:   7,
		Title:    "Write the first rule",
		Body:     "Start with the ID.",
		Priority: fio.PriorityMedium,
		Status:   fio.StatusOpen,
		Phase:    fio.PhaseTodo,
		AuthorID: someAuthorID,
	}
}

// TestValidate breaks one rule per case, starting from validFio. A new rule
// adds rows here.
func TestValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		mutate  func(f *fio.Fio)
		wantErr error
	}{
		{name: "valid Fio is accepted", mutate: func(*fio.Fio) {}},
		{name: "empty ID is rejected", mutate: func(f *fio.Fio) { f.ID = fio.EmptyID }, wantErr: fio.ErrEmptyID},
		{name: "Number one is accepted", mutate: func(f *fio.Fio) { f.Number = 1 }},
		{name: "Number zero is rejected", mutate: func(f *fio.Fio) { f.Number = 0 }, wantErr: fio.ErrInvalidNumber},
		{name: "negative Number is rejected", mutate: func(f *fio.Fio) { f.Number = -1 }, wantErr: fio.ErrInvalidNumber},
		{name: "empty Title is rejected", mutate: func(f *fio.Fio) { f.Title = "" }, wantErr: fio.ErrBlankTitle},
		{name: "whitespace Title is rejected", mutate: func(f *fio.Fio) { f.Title = " \t\n " }, wantErr: fio.ErrBlankTitle},
		{name: "empty Body is accepted", mutate: func(f *fio.Fio) { f.Body = "" }},
		{name: "Priority urgent is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityUrgent }},
		{name: "Priority high is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityHigh }},
		{name: "Priority low is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityLow }},
		{name: "Priority none is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityNone }},
		{name: "empty Priority is rejected", mutate: func(f *fio.Fio) { f.Priority = "" }, wantErr: fio.ErrInvalidPriority},
		{name: "unknown Priority is rejected", mutate: func(f *fio.Fio) { f.Priority = unknownValue }, wantErr: fio.ErrInvalidPriority},
		{name: "empty AuthorID is rejected", mutate: func(f *fio.Fio) { f.AuthorID = "" }, wantErr: fio.ErrEmptyAuthorID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := validFio()
			tt.mutate(&f)

			err := f.Validate()
			if tt.wantErr == nil {
				assert.NoError(t, err)

				return
			}

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

// TestValidateReportsOnlyKnownSentinels guards the mapping from rules to
// sentinels: every new rule adds its sentinel to knownSentinels and breaks
// itself in the Fio below.
func TestValidateReportsOnlyKnownSentinels(t *testing.T) {
	t.Parallel()

	knownSentinels := []error{
		fio.ErrEmptyID,
		fio.ErrInvalidNumber,
		fio.ErrBlankTitle,
		fio.ErrInvalidPriority,
		fio.ErrEmptyAuthorID,
	}

	brokenEverywhere := fio.Fio{
		ID:       fio.EmptyID,
		Number:   0,
		Title:    " ",
		Priority: unknownValue,
		AuthorID: "",
	}

	err := brokenEverywhere.Validate()
	require.Error(t, err)
	require.NotErrorIs(t, err, fio.ErrInvalid)

	joined, ok := err.(interface{ Unwrap() []error })
	require.True(t, ok, "Validate must join its errors")

	for _, got := range joined.Unwrap() {
		assert.Contains(t, knownSentinels, got)
	}

	for _, want := range knownSentinels {
		assert.ErrorIs(t, err, want)
	}
}
