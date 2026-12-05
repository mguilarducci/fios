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
// adds rows here. notWantErr names an error the case must not report, so one
// mistake produces one error.
func TestValidate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		mutate     func(f *fio.Fio)
		wantErr    error
		notWantErr error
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
		{name: "empty Status is rejected", mutate: func(f *fio.Fio) { f.Status = "" }, wantErr: fio.ErrInvalidStatus, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "unknown Status is rejected", mutate: func(f *fio.Fio) { f.Status = unknownValue }, wantErr: fio.ErrInvalidStatus, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "unknown Status with a closed Phase is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = unknownValue, fio.PhaseDone }, wantErr: fio.ErrInvalidStatus, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "empty Phase is rejected", mutate: func(f *fio.Fio) { f.Phase = "" }, wantErr: fio.ErrInvalidPhase, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "unknown Phase is rejected", mutate: func(f *fio.Fio) { f.Phase = unknownValue }, wantErr: fio.ErrInvalidPhase, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "unknown Phase with closed Status is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, unknownValue }, wantErr: fio.ErrInvalidPhase, notWantErr: fio.ErrPhaseNotInStatus},
		{name: "open backlog is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseBacklog }},
		{name: "open todo is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseTodo }},
		{name: "open in_progress is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseInProgress }},
		{name: "open review is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseReview }},
		{name: "open done is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseDone }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "open canceled is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseCanceled }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "closed backlog is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseBacklog }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "closed todo is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseTodo }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "closed in_progress is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseInProgress }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "closed review is rejected", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseReview }, wantErr: fio.ErrPhaseNotInStatus},
		{name: "closed done is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseDone }},
		{name: "closed canceled is accepted", mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseCanceled }},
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

			require.ErrorIs(t, err, tt.wantErr)
			// With no notWantErr this checks errors.Is(err, nil), which is
			// false for the non-nil err above, so it always passes.
			assert.NotErrorIs(t, err, tt.notWantErr)
		})
	}
}

// TestValidateReportsOnlyKnownSentinels guards the mapping from rules to
// sentinels: every new rule adds its sentinel to knownSentinels and breaks
// itself in one of the Fios below.
func TestValidateReportsOnlyKnownSentinels(t *testing.T) {
	t.Parallel()

	knownSentinels := []error{
		fio.ErrEmptyID,
		fio.ErrInvalidNumber,
		fio.ErrBlankTitle,
		fio.ErrInvalidPriority,
		fio.ErrInvalidStatus,
		fio.ErrInvalidPhase,
		fio.ErrPhaseNotInStatus,
		fio.ErrEmptyAuthorID,
	}

	// A Phase can only miss its Status when both are known, so the in_status
	// rule breaks in a Fio of its own.
	brokenFios := []fio.Fio{
		{
			ID:       fio.EmptyID,
			Number:   0,
			Title:    " ",
			Priority: unknownValue,
			Status:   unknownValue,
			Phase:    unknownValue,
			AuthorID: "",
		},
		{
			ID:       fio.ID(someID),
			Number:   1,
			Title:    "Done while open",
			Priority: fio.PriorityNone,
			Status:   fio.StatusOpen,
			Phase:    fio.PhaseDone,
			AuthorID: someAuthorID,
		},
	}

	var got []error

	for _, f := range brokenFios {
		err := f.Validate()
		require.Error(t, err)
		require.NotErrorIs(t, err, fio.ErrInvalid)

		joined, ok := err.(interface{ Unwrap() []error })
		require.True(t, ok, "Validate must join its errors")

		got = append(got, joined.Unwrap()...)
	}

	for _, g := range got {
		assert.Contains(t, knownSentinels, g)
	}

	for _, want := range knownSentinels {
		assert.Contains(t, got, want)
	}
}
