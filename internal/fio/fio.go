// Package fio defines the Fio domain type.
package fio

import (
	"encoding/json"
	"fmt"

	"github.com/mguilarducci/fios/internal/profile"
)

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
		ID          ID           `json:"id"`
		Number      int          `json:"number"`
		Title       string       `json:"title"`
		Body        string       `json:"body"`
		Priority    Priority     `json:"priority"`
		Status      Status       `json:"status"`
		Phase       Phase        `json:"phase"`
		AuthorID    profile.ID   `json:"author_id"`
		AssigneeIDs []profile.ID `json:"assignee_ids"`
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

	// Statuses. A Fio is closed exactly when its phase is done or cancelled.

	StatusOpen   Status = "open"
	StatusClosed Status = "closed"

	// Phases, in workflow order.

	PhaseBacklog    Phase = "backlog"
	PhaseTodo       Phase = "todo"
	PhaseInProgress Phase = "in_progress"
	PhaseReview     Phase = "review"
	PhaseDone       Phase = "done"
	PhaseCancelled  Phase = "cancelled"
)

func (id ID) String() string {
	return string(id)
}

// IsEmpty reports whether the ID is unset.
func (id ID) IsEmpty() bool {
	return id == EmptyID
}

// MarshalJSON encodes the Fio, writing assignee_ids as [] rather than null
// when there are no assignees.
//
//nolint:gocritic // hugeParam: a value receiver is required, or json.Marshal of a Fio value skips this method.
func (f Fio) MarshalJSON() ([]byte, error) {
	type plain Fio

	p := plain(f)
	if p.AssigneeIDs == nil {
		p.AssigneeIDs = []profile.ID{}
	}

	data, err := json.Marshal(p)
	if err != nil {
		return nil, fmt.Errorf("marshal fio: %w", err)
	}

	return data, nil
}
