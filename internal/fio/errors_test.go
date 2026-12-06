package fio_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

// TestValidationSentinels wants every validation sentinel to be an
// [fio.ErrValidation], to keep its message and to still match itself, also
// when wrapped. A new validation sentinel adds a row here.
func TestValidationSentinels(t *testing.T) {
	t.Parallel()

	tests := []struct {
		sentinel error
		wantMsg  string
	}{
		{sentinel: fio.ErrInvalid, wantMsg: "fio: invalid"},
		{sentinel: fio.ErrEmptyID, wantMsg: "fio: empty ID"},
		{sentinel: fio.ErrInvalidNumber, wantMsg: "fio: invalid number"},
		{sentinel: fio.ErrBlankTitle, wantMsg: "fio: blank title"},
		{sentinel: fio.ErrInvalidPriority, wantMsg: "fio: invalid priority"},
		{sentinel: fio.ErrInvalidStatus, wantMsg: "fio: invalid status"},
		{sentinel: fio.ErrInvalidPhase, wantMsg: "fio: invalid phase"},
		{sentinel: fio.ErrPhaseNotInStatus, wantMsg: "fio: phase not in status"},
		{sentinel: fio.ErrEmptyAuthorID, wantMsg: "fio: empty author ID"},
	}

	for _, tt := range tests {
		t.Run(tt.wantMsg, func(t *testing.T) {
			t.Parallel()

			wrapped := fmt.Errorf("wrapped: %w", tt.sentinel)

			require.ErrorIs(t, wrapped, tt.sentinel)
			require.ErrorIs(t, wrapped, fio.ErrValidation)
			require.EqualError(t, tt.sentinel, tt.wantMsg)
		})
	}
}
