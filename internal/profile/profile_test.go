package profile_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/profile"
)

const (
	someID          = "0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62"
	someDisplayName = "Ada Lovelace"
)

func TestIDString(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		id   profile.ID
		want string
	}{
		{name: "empty", id: profile.EmptyID, want: ""},
		{name: "uuid", id: profile.ID(someID), want: someID},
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
		id   profile.ID
		want bool
	}{
		{name: "empty", id: profile.EmptyID, want: true},
		{name: "uuid", id: profile.ID(someID), want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, tt.id.IsEmpty())
		})
	}
}

func TestProfileMarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		profile profile.Profile
		want    string
	}{
		{
			name:    "named",
			profile: profile.Profile{ID: someID, DisplayName: someDisplayName},
			want:    `{"id":"0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62","display_name":"Ada Lovelace"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := json.Marshal(tt.profile)
			require.NoError(t, err)
			assert.JSONEq(t, tt.want, string(got))
		})
	}
}

func TestProfileUnmarshalJSON(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		data string
		want profile.Profile
	}{
		{
			name: "named",
			data: `{"id":"0193b5a2-8d1f-7e2b-a04c-3b7d9f1e5a62","display_name":"Ada Lovelace"}`,
			want: profile.Profile{ID: someID, DisplayName: someDisplayName},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got profile.Profile
			require.NoError(t, json.Unmarshal([]byte(tt.data), &got))
			assert.Equal(t, tt.want, got)
		})
	}
}
