package api_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"

	"github.com/mguilarducci/fios/internal/api"
	"github.com/mguilarducci/fios/internal/fio"
)

type (
	// fakeStore runs build with a fixed Number and returns the Fio it builds.
	fakeStore struct {
		number int
	}

	// createdFio is the 201 body of POST /api/v1/fios, decoded independently
	// of the generated types.
	createdFio struct {
		ID       uuid.UUID `json:"id"`
		Number   int       `json:"number"`
		Title    string    `json:"title"`
		Body     string    `json:"body"`
		Priority string    `json:"priority"`
		Status   string    `json:"status"`
		Phase    string    `json:"phase"`
		AuthorID uuid.UUID `json:"author_id"`
	}
)

// authorID is the author_id every request sends.
const (
	authorID = "0193b8f0-6c2a-7d3e-9f10-2b3c4d5e6f70"
)

func (s fakeStore) Create(_ context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	return build(s.number)
}

// newServer returns the package's Echo over the real fio.Service, whose
// store numbers every Fio 42.
func newServer(t *testing.T) *echo.Echo {
	t.Helper()

	e, err := api.New(fio.NewService(zap.NewNop(), fakeStore{number: 42}))
	require.NoError(t, err)

	return e
}

// postFios serves POST /api/v1/fios with the given JSON body.
func postFios(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/fios", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	rec := httptest.NewRecorder()
	newServer(t).ServeHTTP(rec, req)

	return rec
}

// decodeCreated asserts a 201 JSON response and returns its body.
func decodeCreated(t *testing.T, rec *httptest.ResponseRecorder) createdFio {
	t.Helper()

	require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
	assert.Equal(t, "application/json", rec.Header().Get("Content-Type"))

	var got createdFio
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))

	return got
}

func TestCreateFio(t *testing.T) {
	t.Parallel()

	rec := postFios(t, `{
		"title": "a title",
		"body": "a body",
		"priority": "high",
		"author_id": "`+authorID+`"
	}`)

	got := decodeCreated(t, rec)

	assert.NotEqual(t, uuid.UUID{}, got.ID)
	assert.Equal(t, createdFio{
		ID:       got.ID,
		Number:   42,
		Title:    "a title",
		Body:     "a body",
		Priority: "high",
		Status:   "open",
		Phase:    "backlog",
		AuthorID: uuid.MustParse(authorID),
	}, got)
	assert.Equal(t, "/api/v1/fios/"+got.ID.String(), rec.Header().Get("Location"))
}

func TestCreateFio_WithoutBody(t *testing.T) {
	t.Parallel()

	rec := postFios(t, `{"title": "a title", "priority": "none", "author_id": "`+authorID+`"}`)

	got := decodeCreated(t, rec)
	assert.Equal(t, "a title", got.Title)

	var fields map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &fields))
	assert.Equal(t, "", fields["body"]) //nolint:testifylint // a missing "body" must fail too, which assert.Empty would accept.
}

func TestCreateFio_RejectsRequestsOutsideTheContract(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{
			name: "missing title",
			body: `{"priority": "high", "author_id": "` + authorID + `"}`,
		},
		{
			name: "empty title",
			body: `{"title": "", "priority": "high", "author_id": "` + authorID + `"}`,
		},
		{
			name: "missing priority",
			body: `{"title": "a title", "author_id": "` + authorID + `"}`,
		},
		{
			name: "unknown priority",
			body: `{"title": "a title", "priority": "critical", "author_id": "` + authorID + `"}`,
		},
		{
			name: "missing author_id",
			body: `{"title": "a title", "priority": "high"}`,
		},
		{
			name: "author_id not a UUID",
			body: `{"title": "a title", "priority": "high", "author_id": "not-a-uuid"}`,
		},
		{
			name: "unknown field",
			body: `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "color": "red"}`,
		},
		{
			name: "server-decided number",
			body: `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "number": 7}`,
		},
		{
			name: "server-decided status",
			body: `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "status": "closed"}`,
		},
		{
			name: "server-decided phase",
			body: `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "phase": "done"}`,
		},
		{
			// additionalProperties: false rejects TITLE as an unknown field,
			// so its empty value never reaches the handler, where a
			// case-insensitive decode could have read it as the title.
			name: "case-variant duplicate of title",
			body: `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "TITLE": ""}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := postFios(t, tt.body)

			assert.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		})
	}
}

func TestServer_RejectsRequestsOutsideTheRoutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		want   int
	}{
		{name: "unknown path", method: http.MethodGet, path: "/api/v1/unknown", want: http.StatusNotFound},
		{name: "path outside the API", method: http.MethodPost, path: "/fios", want: http.StatusNotFound},
		{name: "wrong method", method: http.MethodGet, path: "/api/v1/fios", want: http.StatusMethodNotAllowed},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody)
			rec := httptest.NewRecorder()
			newServer(t).ServeHTTP(rec, req)

			assert.Equal(t, tt.want, rec.Code, rec.Body.String())
		})
	}
}
