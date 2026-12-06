package fio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

// newArgs holds the arguments of one call to [fio.New].
type newArgs struct {
	id       fio.ID
	number   int
	title    string
	body     string
	priority fio.Priority
	authorID string
}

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

// validNewArgs returns arguments that break no rule. Every field has a
// distinct value, so a constructor that swaps two of them is caught.
func validNewArgs() newArgs {
	return newArgs{
		id:       fio.ID(someID),
		number:   42,
		title:    "Write the constructor",
		body:     "Start it open in backlog.",
		priority: fio.PriorityHigh,
		authorID: someAuthorID,
	}
}

// TestNew changes the arguments per case, starting from validNewArgs. A valid
// case checks that every field holds its argument and that the Fio starts
// open in backlog; an invalid case checks every wanted sentinel and the zero
// Fio.
func TestNew(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		mutate   func(a *newArgs)
		wantErrs []error
	}{
		{name: "valid arguments are accepted", mutate: func(*newArgs) {}},
		{name: "Priority urgent is accepted", mutate: func(a *newArgs) { a.priority = fio.PriorityUrgent }},
		{name: "Priority medium is accepted", mutate: func(a *newArgs) { a.priority = fio.PriorityMedium }},
		{name: "Priority low is accepted", mutate: func(a *newArgs) { a.priority = fio.PriorityLow }},
		{name: "Priority none is accepted", mutate: func(a *newArgs) { a.priority = fio.PriorityNone }},
		{name: "empty Body is accepted", mutate: func(a *newArgs) { a.body = "" }},
		{name: "Title and Body are kept untrimmed", mutate: func(a *newArgs) { a.title, a.body = "  padded title\n", "\tpadded body " }},
		{name: "Number one is accepted", mutate: func(a *newArgs) { a.number = 1 }},
		{name: "empty ID is rejected", mutate: func(a *newArgs) { a.id = fio.EmptyID }, wantErrs: []error{fio.ErrEmptyID}},
		{name: "Number zero is rejected", mutate: func(a *newArgs) { a.number = 0 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "negative Number is rejected", mutate: func(a *newArgs) { a.number = -1 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "empty Title is rejected", mutate: func(a *newArgs) { a.title = "" }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "whitespace Title is rejected", mutate: func(a *newArgs) { a.title = " \t\n " }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "empty Priority is rejected", mutate: func(a *newArgs) { a.priority = "" }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "unknown Priority is rejected", mutate: func(a *newArgs) { a.priority = unknownValue }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "empty AuthorID is rejected", mutate: func(a *newArgs) { a.authorID = "" }, wantErrs: []error{fio.ErrEmptyAuthorID}},
		{
			name: "every broken rule is reported",
			mutate: func(a *newArgs) {
				*a = newArgs{id: fio.EmptyID, number: 0, title: " ", body: "", priority: "", authorID: ""}
			},
			wantErrs: []error{fio.ErrEmptyID, fio.ErrInvalidNumber, fio.ErrBlankTitle, fio.ErrInvalidPriority, fio.ErrEmptyAuthorID},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := validNewArgs()
			tt.mutate(&a)

			got, err := fio.New(a.id, a.number, a.title, a.body, a.priority, a.authorID)

			want := fio.Fio{
				ID:       a.id,
				Number:   a.number,
				Title:    a.title,
				Body:     a.body,
				Priority: a.priority,
				Status:   fio.StatusOpen,
				Phase:    fio.PhaseBacklog,
				AuthorID: a.authorID,
			}

			if len(tt.wantErrs) > 0 {
				want = fio.Fio{}
			}

			requireErrors(t, err, tt.wantErrs)
			assert.Equal(t, want, got)
		})
	}
}

// requireErrors requires err to be nil when wants is empty, and otherwise to
// match every error in wants.
func requireErrors(t *testing.T, err error, wants []error) {
	t.Helper()

	if len(wants) == 0 {
		require.NoError(t, err)

		return
	}

	for _, want := range wants {
		require.ErrorIs(t, err, want)
	}
}
