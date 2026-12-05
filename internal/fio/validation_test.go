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

// TestValidateReportsOnlyKnownSentinels guards the mapping from rules to
// sentinels: every new rule adds its sentinel to knownSentinels and breaks
// itself in the Fio below.
func TestValidateReportsOnlyKnownSentinels(t *testing.T) {
	t.Parallel()

	knownSentinels := []error{
		fio.ErrEmptyID,
	}

	brokenEverywhere := fio.Fio{
		ID: fio.EmptyID,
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
