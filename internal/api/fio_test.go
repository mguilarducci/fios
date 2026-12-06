package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"uuid"

	"github.com/labstack/echo/v5"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/mguilarducci/fios/internal/api"
	"github.com/mguilarducci/fios/internal/fio"
)

type (
	// storeFunc is a fio.Store whose Create calls the function itself.
	storeFunc func(ctx context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error)

	// problem is an RFC 9457 problem body, decoded independently of the
	// generated types.
	problem struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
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

func (f storeFunc) Create(ctx context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	return f(ctx, build)
}

// numbered is a store that numbers every Fio 42 and returns what build
// builds.
func numbered(_ context.Context, build func(number int) (fio.Fio, error)) (fio.Fio, error) {
	return build(42)
}

// newServer returns the package's Echo over the real fio.Service and store,
// logging nowhere.
func newServer(t *testing.T, store fio.Store) *echo.Echo {
	t.Helper()

	logger := zerolog.Nop()

	e, err := api.New(slog.New(zerolog.NewSlogHandler(logger)), fio.NewService(&logger, store))
	require.NoError(t, err)

	return e
}

// newFiosRequest returns a POST /api/v1/fios request with the given JSON
// body.
func newFiosRequest(t *testing.T, body string) *http.Request {
	t.Helper()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/fios", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	return req
}

// serveFios serves POST /api/v1/fios with the given JSON body on e.
func serveFios(t *testing.T, e *echo.Echo, body string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, newFiosRequest(t, body))

	return rec
}

// postFios serves POST /api/v1/fios with the given JSON body on a server
// whose store numbers every Fio 42.
func postFios(t *testing.T, body string) *httptest.ResponseRecorder {
	t.Helper()

	return serveFios(t, newServer(t, storeFunc(numbered)), body)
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

// decodeProblem asserts an RFC 9457 problem response with status and returns
// its body.
func decodeProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) problem {
	t.Helper()

	require.Equal(t, status, rec.Code, rec.Body.String())
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))

	var got problem
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	assert.Equal(t, "about:blank", got.Type)
	assert.Equal(t, status, got.Status)
	assert.Equal(t, http.StatusText(status), got.Title)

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
		// wantDetail, when set, is part of the problem's detail: a contract
		// violation describes what broke in the request.
		wantDetail string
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
			name:       "author_id not a UUID",
			body:       `{"title": "a title", "priority": "high", "author_id": "not-a-uuid"}`,
			wantDetail: `"/author_id": string doesn't match the format "uuid"`,
		},
		{
			name:       "unknown field",
			body:       `{"title": "a title", "priority": "high", "author_id": "` + authorID + `", "color": "red"}`,
			wantDetail: `"color"`,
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

			got := decodeProblem(t, rec, http.StatusBadRequest)
			assert.Contains(t, got.Detail, tt.wantDetail)
		})
	}
}

func TestServer_RejectsRequestsOutsideTheRoutes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		method    string
		path      string
		want      int
		wantAllow string
	}{
		{name: "unknown path", method: http.MethodGet, path: "/api/v1/unknown", want: http.StatusNotFound},
		{name: "path outside the API", method: http.MethodPost, path: "/fios", want: http.StatusNotFound},
		{
			name:      "wrong method",
			method:    http.MethodGet,
			path:      "/api/v1/fios",
			want:      http.StatusMethodNotAllowed,
			wantAllow: "OPTIONS, POST",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tt.method, tt.path, http.NoBody)
			rec := httptest.NewRecorder()
			newServer(t, storeFunc(numbered)).ServeHTTP(rec, req)

			decodeProblem(t, rec, tt.want)
			// RFC 9110 §15.5.6: a 405 lists the methods the resource supports.
			assert.Equal(t, tt.wantAllow, rec.Header().Get("Allow"))
		})
	}
}

func TestServer_AnswersOptionsWithTheAllowedMethods(t *testing.T) {
	t.Parallel()

	req := httptest.NewRequestWithContext(t.Context(), http.MethodOptions, "/api/v1/fios", http.NoBody)
	rec := httptest.NewRecorder()
	newServer(t, storeFunc(numbered)).ServeHTTP(rec, req)

	assert.Equal(t, http.StatusNoContent, rec.Code, rec.Body.String())
	assert.Equal(t, "OPTIONS, POST", rec.Header().Get("Allow"))
}

func TestCreateFio_BlankTitleIsAGenericBadRequest(t *testing.T) {
	t.Parallel()

	rec := postFios(t, `{"title": "   ", "priority": "high", "author_id": "`+authorID+`"}`)

	got := decodeProblem(t, rec, http.StatusBadRequest)
	assert.Equal(t, "Bad Request", got.Detail)
	assert.NotContains(t, rec.Body.String(), "fio:", "the domain error must stay server-side")
}

func TestCreateFio_StoreErrorIsAnOpaqueInternalServerError(t *testing.T) {
	t.Parallel()

	failing := storeFunc(func(context.Context, func(int) (fio.Fio, error)) (fio.Fio, error) {
		return fio.Fio{}, errors.New("connection refused by db.internal:5432")
	})

	rec := serveFios(t, newServer(t, failing), `{"title": "a title", "priority": "high", "author_id": "`+authorID+`"}`)

	got := decodeProblem(t, rec, http.StatusInternalServerError)
	assert.Empty(t, got.Detail)
	assert.NotContains(t, rec.Body.String(), "db.internal")
}

func TestCreateFio_PanicIsAnInternalServerErrorAndTheServerKeepsServing(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32

	panicsOnce := storeFunc(func(ctx context.Context, build func(int) (fio.Fio, error)) (fio.Fio, error) {
		if calls.Add(1) == 1 {
			panic("store exploded") //nolint:forbidigo // the panic is the behavior under test.
		}

		return numbered(ctx, build)
	})

	e := newServer(t, panicsOnce)
	body := `{"title": "a title", "priority": "high", "author_id": "` + authorID + `"}`

	rec := serveFios(t, e, body)

	got := decodeProblem(t, rec, http.StatusInternalServerError)
	assert.Empty(t, got.Detail)

	decodeCreated(t, serveFios(t, e, body))
}
