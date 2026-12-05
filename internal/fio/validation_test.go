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

// validFio returns a Fio that breaks no rule.
func validFio() fio.Fio {
	return fio.Fio{
		ID:       fio.ID(someID),
		Number:   1,
		Title:    "Write the first rule",
		Priority: fio.PriorityMedium,
		Status:   fio.StatusOpen,
		Phase:    fio.PhaseTodo,
		AuthorID: someAuthorID,
	}
}

func TestValidateAcceptsValidFio(t *testing.T) {
	t.Parallel()

	assert.NoError(t, validFio().Validate())
}

func TestValidateRejectsEmptyID(t *testing.T) {
	t.Parallel()

	f := validFio()
	f.ID = fio.EmptyID

	assert.ErrorIs(t, f.Validate(), fio.ErrEmptyID)
}

func TestValidateNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		number  int
		wantErr error
	}{
		{name: "one is accepted", number: 1},
		{name: "zero is rejected", number: 0, wantErr: fio.ErrInvalidNumber},
		{name: "negative is rejected", number: -1, wantErr: fio.ErrInvalidNumber},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := validFio()
			f.Number = tt.number

			err := f.Validate()
			if tt.wantErr == nil {
				assert.NoError(t, err)

				return
			}

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestValidateTitle(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		title   string
		wantErr error
	}{
		{name: "text is accepted", title: "Write the first rule"},
		{name: "empty is rejected", title: "", wantErr: fio.ErrBlankTitle},
		{name: "only whitespace is rejected", title: " \t\n ", wantErr: fio.ErrBlankTitle},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := validFio()
			f.Title = tt.title

			err := f.Validate()
			if tt.wantErr == nil {
				assert.NoError(t, err)

				return
			}

			assert.ErrorIs(t, err, tt.wantErr)
		})
	}
}

func TestValidateAcceptsEmptyBody(t *testing.T) {
	t.Parallel()

	f := validFio()
	f.Body = ""

	assert.NoError(t, f.Validate())
}

func TestValidateRejectsEmptyAuthorID(t *testing.T) {
	t.Parallel()

	f := validFio()
	f.AuthorID = ""

	assert.ErrorIs(t, f.Validate(), fio.ErrEmptyAuthorID)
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
		fio.ErrEmptyAuthorID,
	}

	brokenEverywhere := fio.Fio{
		ID:       fio.EmptyID,
		Number:   0,
		Title:    " ",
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
