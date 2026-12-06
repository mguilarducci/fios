package fio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

const (
	someID = "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51"

	// unknownValue is not a value of any Fio enum type.
	unknownValue = "bogus"
)

func TestIDString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   fio.ID
		want string
	}{
		{name: "empty", id: fio.EmptyID, want: ""},
		{name: "uuid", id: fio.ID(someID), want: someID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.id.String())
		})
	}
}

func TestIDIsEmpty(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   fio.ID
		want bool
	}{
		{name: "empty", id: fio.EmptyID, want: true},
		{name: "uuid", id: fio.ID(someID), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.id.IsEmpty())
		})
	}
}

func TestPriorityIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		priority fio.Priority
		want     bool
	}{
		{name: "urgent", priority: fio.PriorityUrgent, want: true},
		{name: "high", priority: fio.PriorityHigh, want: true},
		{name: "medium", priority: fio.PriorityMedium, want: true},
		{name: "low", priority: fio.PriorityLow, want: true},
		{name: "none", priority: fio.PriorityNone, want: true},
		{name: "empty string", priority: "", want: false},
		{name: "unknown", priority: unknownValue, want: false},
		{name: "wrong case", priority: "High", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.priority.IsValid())
		})
	}
}

func TestStatusIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		status fio.Status
		want   bool
	}{
		{name: "open", status: fio.StatusOpen, want: true},
		{name: "closed", status: fio.StatusClosed, want: true},
		{name: "empty Status", status: "", want: false},
		{name: "unknown Status", status: unknownValue, want: false},
		{name: "wrong-case Status", status: "Open", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.status.IsValid())
		})
	}
}

func TestPhaseIsValid(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		phase fio.Phase
		want  bool
	}{
		{name: "backlog", phase: fio.PhaseBacklog, want: true},
		{name: "todo", phase: fio.PhaseTodo, want: true},
		{name: "in_progress", phase: fio.PhaseInProgress, want: true},
		{name: "review", phase: fio.PhaseReview, want: true},
		{name: "done", phase: fio.PhaseDone, want: true},
		{name: "canceled", phase: fio.PhaseCanceled, want: true},
		{name: "empty Phase", phase: "", want: false},
		{name: "unknown Phase", phase: unknownValue, want: false},
		{name: "wrong-case Phase", phase: "Done", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.phase.IsValid())
		})
	}
}

func TestPhaseStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		phase fio.Phase
		want  fio.Status
	}{
		{name: "backlog is open", phase: fio.PhaseBacklog, want: fio.StatusOpen},
		{name: "todo is open", phase: fio.PhaseTodo, want: fio.StatusOpen},
		{name: "in_progress is open", phase: fio.PhaseInProgress, want: fio.StatusOpen},
		{name: "review is open", phase: fio.PhaseReview, want: fio.StatusOpen},
		{name: "done is closed", phase: fio.PhaseDone, want: fio.StatusClosed},
		{name: "canceled is closed", phase: fio.PhaseCanceled, want: fio.StatusClosed},
		{name: "unknown belongs to no Status", phase: unknownValue, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.phase.Status())
		})
	}
}

// TestNew changes the wanted Fio per case, starting from validFio moved to
// open backlog, and passes its fields to New. validFio gives every field a
// distinct value, so a constructor that swaps two of them is caught. A valid
// case wants that Fio back; an invalid case wants the zero Fio and exactly the
// sentinels in wantErrs, so a rule New fixes itself (Status and Phase) never
// shows up.
func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mutate   func(f *fio.Fio)
		wantErrs []error
	}{
		{name: "valid arguments are accepted", mutate: func(*fio.Fio) {}},
		{name: "Priority urgent is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityUrgent }},
		{name: "Priority high is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityHigh }},
		{name: "Priority low is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityLow }},
		{name: "Priority none is accepted", mutate: func(f *fio.Fio) { f.Priority = fio.PriorityNone }},
		{name: "empty Body is accepted", mutate: func(f *fio.Fio) { f.Body = "" }},
		{name: "Title and Body are kept untrimmed", mutate: func(f *fio.Fio) { f.Title, f.Body = "  padded title\n", "\tpadded body " }},
		{name: "Number one is accepted", mutate: func(f *fio.Fio) { f.Number = 1 }},
		{name: "empty ID is rejected", mutate: func(f *fio.Fio) { f.ID = fio.EmptyID }, wantErrs: []error{fio.ErrEmptyID}},
		{name: "Number zero is rejected", mutate: func(f *fio.Fio) { f.Number = 0 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "negative Number is rejected", mutate: func(f *fio.Fio) { f.Number = -1 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "empty Title is rejected", mutate: func(f *fio.Fio) { f.Title = "" }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "whitespace Title is rejected", mutate: func(f *fio.Fio) { f.Title = " \t\n " }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "empty Priority is rejected", mutate: func(f *fio.Fio) { f.Priority = "" }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "unknown Priority is rejected", mutate: func(f *fio.Fio) { f.Priority = unknownValue }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "empty AuthorID is rejected", mutate: func(f *fio.Fio) { f.AuthorID = "" }, wantErrs: []error{fio.ErrEmptyAuthorID}},
		{
			name: "every broken rule is reported",
			mutate: func(f *fio.Fio) {
				f.ID, f.Number, f.Title, f.Body, f.Priority, f.AuthorID = fio.EmptyID, 0, " ", "", "", ""
			},
			wantErrs: []error{fio.ErrEmptyID, fio.ErrInvalidNumber, fio.ErrBlankTitle, fio.ErrInvalidPriority, fio.ErrEmptyAuthorID},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			want := validFio()
			want.Status, want.Phase = fio.StatusOpen, fio.PhaseBacklog
			tt.mutate(&want)

			got, err := fio.New(want.ID, want.Number, want.Title, want.Body, want.Priority, want.AuthorID)

			if len(tt.wantErrs) > 0 {
				want = fio.Fio{}
			}

			assert.ElementsMatch(t, tt.wantErrs, joinedErrors(t, err))
			assert.Equal(t, want, got)
		})
	}
}

// joinedErrors returns the errors joined in err, or nil when err is nil. It
// fails the test when err does not join its errors.
func joinedErrors(t *testing.T, err error) []error {
	t.Helper()

	if err == nil {
		return nil
	}

	joined, ok := err.(interface{ Unwrap() []error })
	require.True(t, ok, "New must join its errors")

	return joined.Unwrap()
}

// TestMoveToGraph moves a Fio from every Phase, with its matching Status, to
// every Phase. Every move is allowed, and the result carries the target Phase
// and the Status that Phase belongs to.
func TestMoveToGraph(t *testing.T) {
	t.Parallel()

	phases := []struct {
		phase  fio.Phase
		status fio.Status
	}{
		{phase: fio.PhaseBacklog, status: fio.StatusOpen},
		{phase: fio.PhaseTodo, status: fio.StatusOpen},
		{phase: fio.PhaseInProgress, status: fio.StatusOpen},
		{phase: fio.PhaseReview, status: fio.StatusOpen},
		{phase: fio.PhaseDone, status: fio.StatusClosed},
		{phase: fio.PhaseCanceled, status: fio.StatusClosed},
	}

	for _, from := range phases {
		for _, to := range phases {
			t.Run(string(from.phase)+" to "+string(to.phase), func(t *testing.T) {
				t.Parallel()

				f := validFio()
				f.Status, f.Phase = from.status, from.phase

				want := validFio()
				want.Status, want.Phase = to.status, to.phase

				got, err := f.MoveTo(to.phase)

				require.NoError(t, err)
				assert.Equal(t, want, got)
			})
		}
	}
}

// TestMoveTo changes the original Fio per case, starting from validFio, and
// moves it to phase. It wants the original with the changes in want, and the
// original Fio unchanged.
func TestMoveTo(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func(f *fio.Fio)
		phase  fio.Phase
		want   func(f *fio.Fio)
	}{
		{
			name:   "move to the current Phase returns an equal Fio",
			mutate: func(*fio.Fio) {},
			phase:  fio.PhaseTodo,
			want:   func(*fio.Fio) {},
		},
		{
			name:   "move to a closed Phase closes the Fio",
			mutate: func(*fio.Fio) {},
			phase:  fio.PhaseDone,
			want:   func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseDone },
		},
		{
			name:   "move from a closed Phase reopens the Fio",
			mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseCanceled },
			phase:  fio.PhaseInProgress,
			want:   func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseInProgress },
		},
		{
			name:   "Phase that disagrees with Status in the original is fixed by the move",
			mutate: func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseDone },
			phase:  fio.PhaseReview,
			want:   func(f *fio.Fio) { f.Status, f.Phase = fio.StatusOpen, fio.PhaseReview },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			original := validFio()
			tt.mutate(&original)
			snapshot := original

			got, err := original.MoveTo(tt.phase)

			require.NoError(t, err)
			assert.Equal(t, snapshot, original, "the original Fio must not change")

			want := validFio()
			tt.mutate(&want)
			tt.want(&want)
			assert.Equal(t, want, got)
		})
	}
}

// TestMoveToRejects changes the original Fio per case, starting from validFio,
// and moves it to phase. It wants the zero Fio and wantErr, but never
// notWantErr, so one mistake produces one error, and the original Fio
// unchanged.
func TestMoveToRejects(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		mutate     func(f *fio.Fio)
		phase      fio.Phase
		wantErr    error
		notWantErr error
	}{
		{name: "empty Phase is rejected", mutate: func(*fio.Fio) {}, phase: "", wantErr: fio.ErrInvalidPhase, notWantErr: fio.ErrInvalidStatus},
		{name: "unknown Phase is rejected", mutate: func(*fio.Fio) {}, phase: unknownValue, wantErr: fio.ErrInvalidPhase, notWantErr: fio.ErrInvalidStatus},
		{
			name:       "unknown Phase from a closed Fio is rejected",
			mutate:     func(f *fio.Fio) { f.Status, f.Phase = fio.StatusClosed, fio.PhaseDone },
			phase:      unknownValue,
			wantErr:    fio.ErrInvalidPhase,
			notWantErr: fio.ErrInvalidStatus,
		},
		{
			name:       "unknown Phase from an original with a blank Title reports only the Phase",
			mutate:     func(f *fio.Fio) { f.Title = " " },
			phase:      unknownValue,
			wantErr:    fio.ErrInvalidPhase,
			notWantErr: fio.ErrBlankTitle,
		},
		{name: "blank Title in the original is rejected", mutate: func(f *fio.Fio) { f.Title = " " }, phase: fio.PhaseInProgress, wantErr: fio.ErrBlankTitle},
		{name: "blank Title in the original is rejected on a move to the current Phase", mutate: func(f *fio.Fio) { f.Title = " " }, phase: fio.PhaseTodo, wantErr: fio.ErrBlankTitle},
		{name: "empty AuthorID in the original is rejected", mutate: func(f *fio.Fio) { f.AuthorID = "" }, phase: fio.PhaseCanceled, wantErr: fio.ErrEmptyAuthorID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			original := validFio()
			tt.mutate(&original)
			snapshot := original

			got, err := original.MoveTo(tt.phase)

			require.ErrorIs(t, err, tt.wantErr)

			if tt.notWantErr != nil {
				require.NotErrorIs(t, err, tt.notWantErr)
			}

			assert.Equal(t, fio.Fio{}, got)
			assert.Equal(t, snapshot, original, "the original Fio must not change")
		})
	}
}
