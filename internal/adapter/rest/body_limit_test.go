package rest

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

// postBody sends a POST with a body of size bytes through BodyLimit(limit)
// and returns the response status.
func postBody(t *testing.T, limit string, size int) int {
	t.Helper()
	e := echo.New()
	e.Use(BodyLimit(limit))
	e.POST("/echo", func(c echo.Context) error {
		if _, err := io.ReadAll(c.Request().Body); err != nil {
			return err
		}
		return c.NoContent(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodPost, "/echo", strings.NewReader(strings.Repeat("a", size)))
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, req)
	return rec.Code
}

func TestBodyLimit(t *testing.T) {
	cases := map[string]struct {
		limit string
		size  int
		want  int
	}{
		// KiB is 1,024 bytes; Echo reads "K" as 1,000.
		"64KiB at the limit":   {limit: "64KiB", size: 64 * 1024, want: http.StatusOK},
		"64KiB over the limit": {limit: "64KiB", size: 64*1024 + 1, want: http.StatusRequestEntityTooLarge},
		"1KiB over the limit":  {limit: "1KiB", size: 1024 + 1, want: http.StatusRequestEntityTooLarge},
		"1M at the limit":      {limit: "1M", size: 1000 * 1000, want: http.StatusOK},
	}

	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, postBody(t, tc.limit, tc.size))
		})
	}
}
