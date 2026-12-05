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
