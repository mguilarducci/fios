package fio_test

import (
	"context"
	"errors"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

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

// newService returns a Service that takes Numbers from numberer and logs to
// the returned in-memory logs, at every level.
func newService(numberer fio.Numberer) (*fio.Service, *observer.ObservedLogs) {
	core, logs := observer.New(zapcore.DebugLevel)

	return fio.NewService(zap.New(core), numberer), logs
}

// TestCreate creates a Fio with a distinct value per argument, so a Create
// that swaps two of them is caught.
func TestCreate(t *testing.T) {
	t.Parallel()

	service, _ := newService(&fakeNumberer{number: 42})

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

	service, _ := newService(&fakeNumberer{number: 1})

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

func TestCreatePassesContextToNumberer(t *testing.T) {
	t.Parallel()

	ctx := t.Context()
	numberer := &fakeNumberer{number: 1}
	service, _ := newService(numberer)

	_, err := service.Create(ctx, "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	assert.Same(t, ctx, numberer.gotCtx)
}

// TestCreateLogsCreation wants exactly one entry for a created Fio, carrying
// its ID, Number and AuthorID under OpenTelemetry-style keys, and neither its
// Title nor its Body.
func TestCreateLogsCreation(t *testing.T) {
	t.Parallel()

	service, logs := newService(&fakeNumberer{number: 42})

	got, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())
	require.NoError(t, err)

	entries := logs.AllUntimed()
	require.Len(t, entries, 1)

	entry := entries[0]
	assert.Equal(t, zapcore.InfoLevel, entry.Level)
	assert.Equal(t, "fio created", entry.Message)
	assert.Equal(t, "fio", entry.LoggerName)
	assert.Equal(t, map[string]any{
		"fios.fio.id":        got.ID.String(),
		"fios.fio.number":    int64(got.Number),
		"fios.fio.author.id": got.AuthorID.String(),
	}, entry.ContextMap())
}

func TestCreateNumbererError(t *testing.T) {
	t.Parallel()

	errNumberer := errors.New("numberer failed")
	service, logs := newService(&fakeNumberer{err: errNumberer})

	got, err := service.Create(t.Context(), "a title", "a body", fio.PriorityHigh, someAuthorID())

	require.ErrorIs(t, err, errNumberer)
	require.EqualError(t, err, "fio: next number: numberer failed")
	assert.Equal(t, fio.Fio{}, got)
	assert.Zero(t, logs.Len(), "Create must not log an error it returns")
}

// TestCreateRejects passes valid arguments changed per case, with a Number
// from the Numberer, and wants the zero Fio, exactly the sentinels in
// wantErrs, and no log entry.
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

			service, logs := newService(&fakeNumberer{number: a.number})

			got, err := service.Create(t.Context(), a.title, a.body, a.priority, a.authorID)

			assert.ElementsMatch(t, tt.wantErrs, joinedErrors(t, err))
			assert.Equal(t, fio.Fio{}, got)
			assert.Zero(t, logs.Len(), "Create must not log an error it returns")
		})
	}
}
