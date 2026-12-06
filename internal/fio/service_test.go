package fio_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

// fakeNumberer hands out a fixed Number, or fails with err, and records the
// context it received.
type fakeNumberer struct {
	number int
	err    error
	gotCtx context.Context //nolint:containedctx // records the context Create passes through.
}

func (n *fakeNumberer) NextNumber(ctx context.Context) (int, error) {
	n.gotCtx = ctx

	return n.number, n.err
}

// TestCreate creates a Fio with a distinct value per argument, so a Create
// that swaps two of them is caught.
func TestCreate(t *testing.T) {
	t.Parallel()

	numberer := &fakeNumberer{number: 42}

	got, err := fio.NewService(numberer).Create(t.Context(), "a title", "a body", fio.PriorityHigh, "an author")
	require.NoError(t, err)

	assert.Equal(t, "a title", got.Title)
	assert.Equal(t, "a body", got.Body)
	assert.Equal(t, fio.PriorityHigh, got.Priority)
	assert.Equal(t, "an author", got.AuthorID)
	assert.Equal(t, 42, got.Number)
	assert.Equal(t, fio.StatusOpen, got.Status)
	assert.Equal(t, fio.PhaseBacklog, got.Phase)
}

func TestCreateGeneratesDistinctUUIDv7IDs(t *testing.T) {
	t.Parallel()

	service := fio.NewService(&fakeNumberer{number: 1})

	first, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, "an author")
	require.NoError(t, err)

	second, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, "an author")
	require.NoError(t, err)

	for _, f := range []fio.Fio{first, second} {
		id, err := uuid.Parse(f.ID.String())
		require.NoError(t, err)
		assert.Equal(t, byte(7), id[6]>>4, "ID %s must be a UUID version 7", f.ID)
	}

	assert.NotEqual(t, first.ID, second.ID)
}

func TestCreatePassesContextToNumberer(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	numberer := &fakeNumberer{number: 1}

	_, err := fio.NewService(numberer).Create(ctx, "a title", "a body", fio.PriorityHigh, "an author")
	require.NoError(t, err)

	assert.Same(t, ctx, numberer.gotCtx)
}

func TestCreateNumbererError(t *testing.T) {
	t.Parallel()

	errNumberer := errors.New("numberer failed")

	got, err := fio.NewService(&fakeNumberer{err: errNumberer}).
		Create(t.Context(), "a title", "a body", fio.PriorityHigh, "an author")

	require.ErrorIs(t, err, errNumberer)
	require.EqualError(t, err, "fio: next number: numberer failed")
	assert.Equal(t, fio.Fio{}, got)
}

// TestCreateRejects passes valid arguments changed per case, with a Number
// from the Numberer, and wants the zero Fio and exactly the sentinels in
// wantErrs.
func TestCreateRejects(t *testing.T) {
	t.Parallel()

	type args struct {
		number   int
		title    string
		body     string
		priority fio.Priority
		authorID string
	}

	tests := []struct {
		name     string
		mutate   func(a *args)
		wantErrs []error
	}{
		{name: "empty Title", mutate: func(a *args) { a.title = "" }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "whitespace Title", mutate: func(a *args) { a.title = whitespace }, wantErrs: []error{fio.ErrBlankTitle}},
		{name: "empty Priority", mutate: func(a *args) { a.priority = "" }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "unknown Priority", mutate: func(a *args) { a.priority = unknownValue }, wantErrs: []error{fio.ErrInvalidPriority}},
		{name: "empty AuthorID", mutate: func(a *args) { a.authorID = "" }, wantErrs: []error{fio.ErrEmptyAuthorID}},
		{name: "Number zero", mutate: func(a *args) { a.number = 0 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "negative Number", mutate: func(a *args) { a.number = -1 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{
			name: "every broken rule",
			mutate: func(a *args) {
				a.title, a.priority, a.authorID = whitespace, "", ""
			},
			wantErrs: []error{fio.ErrBlankTitle, fio.ErrInvalidPriority, fio.ErrEmptyAuthorID},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := args{number: 7, title: "a title", body: "a body", priority: fio.PriorityLow, authorID: "an author"}
			tt.mutate(&a)

			got, err := fio.NewService(&fakeNumberer{number: a.number}).
				Create(t.Context(), a.title, a.body, a.priority, a.authorID)

			assert.ElementsMatch(t, tt.wantErrs, joinedErrors(t, err))
			assert.Equal(t, fio.Fio{}, got)
		})
	}
}
