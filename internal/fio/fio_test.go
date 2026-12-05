package fio_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
	"github.com/mguilarducci/fios/internal/profile"
)

const (
	someID          = "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51"
	someTitle       = "Plan the launch"
	someBody        = "Ship the **beta** by Friday."
	someAuthorID    = "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"
	someAssigneeID  = "0193b5a2-9e20-7f3c-b15d-4c8eaf2f6b73"
	otherAssigneeID = "0193b5a2-af31-7a4d-c26e-5d9fb03a7c84"

	completeFioJSON = `{
	"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
	"number": 7,
	"title": "Plan the launch",
	"body": "Ship the **beta** by Friday.",
	"priority": "high",
	"status": "open",
	"phase": "todo",
	"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
	"assignee_ids": ["0193b5a2-9e20-7f3c-b15d-4c8eaf2f6b73", "0193b5a2-af31-7a4d-c26e-5d9fb03a7c84"]
}`
)

func completeFio() fio.Fio {
	return fio.Fio{
		ID:          someID,
		Number:      7,
		Title:       someTitle,
		Body:        someBody,
		Priority:    fio.PriorityHigh,
		Status:      fio.StatusOpen,
		Phase:       fio.PhaseTodo,
		AuthorID:    someAuthorID,
		AssigneeIDs: []profile.ID{someAssigneeID, otherAssigneeID},
	}
}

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

func TestFioMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fio  fio.Fio
		want string
	}{
		{
			name: "complete",
			fio:  completeFio(),
			want: completeFioJSON,
		},
		{
			name: "no assignees",
			fio: fio.Fio{
				ID:       someID,
				Number:   8,
				Title:    someTitle,
				Priority: fio.PriorityNone,
				Status:   fio.StatusOpen,
				Phase:    fio.PhaseBacklog,
				AuthorID: someAuthorID,
			},
			want: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 8,
				"title": "Plan the launch",
				"body": "",
				"priority": "none",
				"status": "open",
				"phase": "backlog",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
				"assignee_ids": []
			}`,
		},
		{
			name: "in progress",
			fio: fio.Fio{
				ID:          someID,
				Number:      9,
				Title:       someTitle,
				Priority:    fio.PriorityUrgent,
				Status:      fio.StatusOpen,
				Phase:       fio.PhaseInProgress,
				AuthorID:    someAuthorID,
				AssigneeIDs: []profile.ID{someAuthorID},
			},
			want: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 9,
				"title": "Plan the launch",
				"body": "",
				"priority": "urgent",
				"status": "open",
				"phase": "in_progress",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
				"assignee_ids": ["0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"]
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tt.fio)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

func TestFioUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
		want fio.Fio
	}{
		{
			name: "complete",
			data: completeFioJSON,
			want: completeFio(),
		},
		{
			name: "no assignees",
			data: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 8,
				"title": "Plan the launch",
				"body": "",
				"priority": "none",
				"status": "closed",
				"phase": "canceled",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
				"assignee_ids": []
			}`,
			want: fio.Fio{
				ID:          someID,
				Number:      8,
				Title:       someTitle,
				Priority:    fio.PriorityNone,
				Status:      fio.StatusClosed,
				Phase:       fio.PhaseCanceled,
				AuthorID:    someAuthorID,
				AssigneeIDs: []profile.ID{},
			},
		},
		{
			name: "in progress",
			data: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 9,
				"title": "Plan the launch",
				"body": "",
				"priority": "urgent",
				"status": "open",
				"phase": "in_progress",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
				"assignee_ids": ["0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"]
			}`,
			want: fio.Fio{
				ID:          someID,
				Number:      9,
				Title:       someTitle,
				Priority:    fio.PriorityUrgent,
				Status:      fio.StatusOpen,
				Phase:       fio.PhaseInProgress,
				AuthorID:    someAuthorID,
				AssigneeIDs: []profile.ID{someAuthorID},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got fio.Fio
			require.NoError(t, json.Unmarshal([]byte(tt.data), &got))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFioJSONRoundTripWithoutAssignees(t *testing.T) {
	t.Parallel()

	const want = `{
		"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
		"number": 8,
		"title": "Plan the launch",
		"body": "",
		"priority": "none",
		"status": "open",
		"phase": "backlog",
		"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
		"assignee_ids": []
	}`

	tests := []struct {
		name string
		data string
	}{
		{
			name: "null assignees",
			data: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 8,
				"title": "Plan the launch",
				"body": "",
				"priority": "none",
				"status": "open",
				"phase": "backlog",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62",
				"assignee_ids": null
			}`,
		},
		{
			name: "missing assignees",
			data: `{
				"id": "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51",
				"number": 8,
				"title": "Plan the launch",
				"body": "",
				"priority": "none",
				"status": "open",
				"phase": "backlog",
				"author_id": "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"
			}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var decoded fio.Fio
			require.NoError(t, json.Unmarshal([]byte(tt.data), &decoded))

			got, err := json.Marshal(decoded)
			require.NoError(t, err)
			assert.JSONEq(t, want, string(got))
		})
	}
}
