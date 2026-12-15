package middleware_test

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"homework04/middleware"
)

func TestLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var output bytes.Buffer
	r := gin.New()
	r.Use(middleware.Logger(&output), gin.Recovery())
	r.GET("/ok", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	r.POST("/protected", middleware.AuthRequired("secret"), func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/panic", func(c *gin.Context) { panic("test panic") })
	cases := []struct {
		method, path string
		status       int
	}{
		{http.MethodGet, "/ok?secret=hidden", 204},
		{http.MethodPost, "/protected", 401},
		{http.MethodGet, "/missing", 404},
		{http.MethodGet, "/panic", 500},
	}
	for _, tc := range cases {
		output.Reset()
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
		if w.Code != tc.status {
			t.Fatalf("%s: status %d, want %d", tc.path, w.Code, tc.status)
		}
		path := strings.Split(tc.path, "?")[0]
		want := regexp.MustCompile(`^\[` + tc.method + `\] ` + regexp.QuoteMeta(path) + ` ` + regexp.QuoteMeta(strconv.Itoa(tc.status)) + ` [0-9.]+(ns|µs|ms|s|m.*|h.*)\n$`)
		if !want.MatchString(output.String()) {
			t.Fatalf("unexpected log: %q", output.String())
		}
	}
}
