package api_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

// requestIDCase is a request whose response must carry a request ID.
type requestIDCase struct {
	name    string
	request func(t *testing.T) *http.Request
}

// requestIDCases returns requests that end in a success, an error from a
// handler and an error from the router.
func requestIDCases() []requestIDCase {
	return []requestIDCase{
		{
			name: "created",
			request: func(t *testing.T) *http.Request {
				t.Helper()

				return newFiosRequest(t, `{"title": "a title", "priority": "high", "author_id": "`+authorID+`"}`)
			},
		},
		{
			name: "bad request",
			request: func(t *testing.T) *http.Request {
				t.Helper()

				return newFiosRequest(t, `{}`)
			},
		},
		{
			name: "not found",
			request: func(t *testing.T) *http.Request {
				t.Helper()

				return httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/v1/unknown", http.NoBody)
			},
		},
	}
}

// serveRequest serves req on a server whose store numbers every Fio 42.
func serveRequest(t *testing.T, req *http.Request) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	newServer(t, storeFunc(numbered)).ServeHTTP(rec, req)

	return rec
}

func TestServer_GeneratesARequestIDWhenTheRequestHasNone(t *testing.T) {
	t.Parallel()

	for _, tt := range requestIDCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			rec := serveRequest(t, tt.request(t))

			assert.NotEmpty(t, rec.Header().Get(echo.HeaderXRequestID))
		})
	}
}

func TestServer_EchoesTheRequestID(t *testing.T) {
	t.Parallel()

	for _, tt := range requestIDCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := tt.request(t)
			req.Header.Set(echo.HeaderXRequestID, "a-request-id")

			rec := serveRequest(t, req)

			assert.Equal(t, "a-request-id", rec.Header().Get(echo.HeaderXRequestID))
		})
	}
}
