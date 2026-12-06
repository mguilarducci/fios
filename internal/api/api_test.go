package api_test

import (
	"net/http"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
)

func TestServer_AnswersWithARequestID(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		method string
		path   string
		body   string
	}{
		{
			name:   "created",
			method: http.MethodPost,
			path:   fiosPath,
			body:   `{"title": "a title", "priority": "high", "author_id": "` + authorID + `"}`,
		},
		{name: "bad request", method: http.MethodPost, path: fiosPath, body: `{}`},
		{name: "not found", method: http.MethodGet, path: "/api/v1/unknown"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			generated := serve(t, newRequest(t, tt.method, tt.path, tt.body))
			assert.NotEmpty(t, generated.Header().Get(echo.HeaderXRequestID), "a request without one gets one")

			req := newRequest(t, tt.method, tt.path, tt.body)
			req.Header.Set(echo.HeaderXRequestID, "a-request-id")
			assert.Equal(t, "a-request-id", serve(t, req).Header().Get(echo.HeaderXRequestID), "a request's own is echoed")
		})
	}
}
