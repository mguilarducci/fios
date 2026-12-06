package fio_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"uuid"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/fio"
)

type (
	// fakeStore runs build with a fixed Number and returns what build
	// returns. When build succeeds and err is set, it fails with err, as a
	// Store whose commit fails would. It records the context it received.
	fakeStore struct {
		number int
		err    error
		gotCtx context.Context //nolint:containedctx // records the context Create passes through.
	}

	// wrappingStore runs build with Number 1 and returns build's error
	// wrapped, as a Store adapter that adds context to every error might.
	wrappingStore struct{}
)

func (s *fakeStore) Create(ctx context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	s.gotCtx = ctx

	f, err := build(s.number)
	if err != nil {
		return fio.Fio{}, err
	}

	if s.err != nil {
		return fio.Fio{}, s.err
	}

	return f, nil
}

func (wrappingStore) Create(_ context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	f, err := build(1)
	if err != nil {
		return fio.Fio{}, fmt.Errorf("wrapping store: %w", err)
	}

	return f, nil
}

// newService returns a Service that stores Fios in store and discards its
// log lines.
func newService(store fio.Store) *fio.Service {
	logger := zerolog.Nop()

	return fio.NewService(&logger, store)
}

// TestCreate creates a Fio with a distinct value per argument, so a Create
// that swaps two of them is caught.
func TestCreate(t *testing.T) {
	t.Parallel()

	service := newService(&fakeStore{number: 42})

	got, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	assert.Equal(t, "a title", got.Title)
	assert.Equal(t, "a body", got.Body)
	assert.Equal(t, fio.PriorityHigh, got.Priority)
	assert.Equal(t, someAuthorID(), got.AuthorID)
	assert.Equal(t, 42, got.Number)
	assert.Equal(t, fio.StatusOpen, got.Status)
	assert.Equal(t, fio.PhaseBacklog, got.Phase)
}

func TestCreateGeneratesDistinctUUIDv7IDs(t *testing.T) {
	t.Parallel()

	service := newService(&fakeStore{number: 1})

	first, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	second, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	for _, f := range []fio.Fio{first, second} {
		id := uuid.UUID(f.ID)
		// The version is the high nibble of octet 6 (RFC 9562, Section 4.2).
		assert.Equal(t, byte(7), id[6]>>4, "ID %s must be a UUID version 7", f.ID)
	}

	assert.NotEqual(t, first.ID, second.ID)
}

func TestCreatePassesContextToStore(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	store := &fakeStore{number: 1}
	service := newService(store)

	_, err := service.Create(ctx, "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	assert.Same(t, ctx, store.gotCtx)
}

func TestCreateStoreError(t *testing.T) {
	t.Parallel()

	errStore := errors.New("store failed")
	service := newService(&fakeStore{number: 1, err: errStore})

	got, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())

	require.ErrorIs(t, err, errStore)
	require.EqualError(t, err, "fio: store: store failed")
	require.NotErrorIs(t, err, fio.ErrValidation)
	assert.Equal(t, fio.Fio{}, got)
}

// TestCreateRejects passes valid arguments changed per case, with a Number
// the Store hands to build, and wants the zero Fio, an [fio.ErrValidation],
// and exactly the sentinels in wantErrs.
func TestCreateRejects(t *testing.T) {
	t.Parallel()

	type args struct {
		number   int
		title    string
		body     string
		priority fio.Priority
		authorID uuid.UUID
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
		{name: "empty AuthorID", mutate: func(a *args) { a.authorID = uuid.UUID{} }, wantErrs: []error{fio.ErrEmptyAuthorID}},
		{name: "Number zero", mutate: func(a *args) { a.number = 0 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{name: "negative Number", mutate: func(a *args) { a.number = -1 }, wantErrs: []error{fio.ErrInvalidNumber}},
		{
			name: "every broken rule",
			mutate: func(a *args) {
				a.title, a.priority, a.authorID = whitespace, "", uuid.UUID{}
			},
			wantErrs: []error{fio.ErrBlankTitle, fio.ErrInvalidPriority, fio.ErrEmptyAuthorID},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			a := args{number: 7, title: "a title", body: "a body", priority: fio.PriorityLow, authorID: someAuthorID()}
			tt.mutate(&a)

			service := newService(&fakeStore{number: a.number})

			got, err := service.Create(t.Context(), a.title, a.body, a.priority, a.authorID)

			assert.ElementsMatch(t, tt.wantErrs, joinedErrors(t, err))
			require.ErrorIs(t, err, fio.ErrValidation)
			assert.Equal(t, fio.Fio{}, got)
		})
	}
}

// TestCreateReturnsBuildErrorUnchanged wants the error [fio.New] reported,
// not the Store's wrapping of it.
func TestCreateReturnsBuildErrorUnchanged(t *testing.T) {
	t.Parallel()

	service := newService(wrappingStore{})

	got, err := service.Create(t.Context(), whitespace, "a body", fio.PriorityHigh, someAuthorID())

	assert.Equal(t, []error{fio.ErrBlankTitle}, joinedErrors(t, err))
	require.ErrorIs(t, err, fio.ErrValidation)
	assert.Equal(t, fio.Fio{}, got)
}
