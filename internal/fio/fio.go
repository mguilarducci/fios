// Package fio defines the Fio domain type.
package fio

type (
	// ID is a UUID in text form.
	ID string

	// Priority is how urgent a Fio is.
	Priority string

	// Status is whether a Fio is still active.
	Status string

	// Phase is where a Fio stands in its workflow.
	Phase string

	// Fio is a timeline of activities.
	Fio struct {
		ID       ID     `validate:"required"`
		Number   int    `validate:"gte=1"`
		Title    string `validate:"notblank"`
		Body     string
		Priority Priority `validate:"priority"`
		Status   Status   `validate:"status"`
		Phase    Phase    `validate:"phase,in_status=Status"`

		// AuthorID identifies the Author: an opaque identifier, currently a
		// UUID in text form.
		AuthorID string `validate:"required"`
	}
)

// Values of the Fio types.
const (
	// EmptyID is an unset ID.
	EmptyID ID = ""

	// Priorities, from most to least urgent.

	PriorityUrgent Priority = "urgent"
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
	PriorityNone   Priority = "none"

	// Statuses. A Fio is closed exactly when its phase is done or canceled.

	StatusOpen   Status = "open"
	StatusClosed Status = "closed"

	// Phases, in workflow order.

	PhaseBacklog    Phase = "backlog"
	PhaseTodo       Phase = "todo"
	PhaseInProgress Phase = "in_progress"
	PhaseReview     Phase = "review"
	PhaseDone       Phase = "done"
	PhaseCanceled   Phase = "canceled"
)

func (id ID) String() string {
	return string(id)
}

// IsEmpty reports whether the ID is unset.
func (id ID) IsEmpty() bool {
	return id == EmptyID
}

// IsValid reports whether the Priority is one of the defined Priorities.
func (p Priority) IsValid() bool {
	switch p {
	case PriorityUrgent, PriorityHigh, PriorityMedium, PriorityLow, PriorityNone:
		return true
	default:
		return false
	}
}

// IsValid reports whether the Status is one of the defined Statuses.
func (s Status) IsValid() bool {
	switch s {
	case StatusOpen, StatusClosed:
		return true
	default:
		return false
	}
}

// IsValid reports whether the Phase is one of the defined Phases.
func (p Phase) IsValid() bool {
	switch p {
	case PhaseBacklog, PhaseTodo, PhaseInProgress, PhaseReview, PhaseDone, PhaseCanceled:
		return true
	default:
		return false
	}
}

// Status returns the Status the Phase belongs to: backlog, todo, in_progress
// and review belong to open; done and canceled belong to closed. An unknown
// Phase belongs to no Status and returns the empty Status.
func (p Phase) Status() Status {
	switch p {
	case PhaseBacklog, PhaseTodo, PhaseInProgress, PhaseReview:
		return StatusOpen
	case PhaseDone, PhaseCanceled:
		return StatusClosed
	default:
		return ""
	}
}
