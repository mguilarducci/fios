package fio_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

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
