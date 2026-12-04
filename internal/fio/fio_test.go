package fio_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

const (
	someID    = "0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51"
	someTitle = "Plan the launch"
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

func TestFioMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		fio  fio.Fio
		want string
	}{
		{
			name: "numbered",
			fio:  fio.Fio{ID: someID, Number: 7, Title: someTitle},
			want: `{"id":"0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51","number":7,"title":"Plan the launch"}`,
		},
		{
			name: "zero number",
			fio:  fio.Fio{ID: someID, Title: someTitle},
			want: `{"id":"0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51","number":0,"title":"Plan the launch"}`,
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
			name: "numbered",
			data: `{"id":"0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51","number":7,"title":"Plan the launch"}`,
			want: fio.Fio{ID: someID, Number: 7, Title: someTitle},
		},
		{
			name: "missing number",
			data: `{"id":"0193b5a2-7c4e-7d1a-9f3b-2a6c8e0d4f51","title":"Plan the launch"}`,
			want: fio.Fio{ID: someID, Title: someTitle},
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
