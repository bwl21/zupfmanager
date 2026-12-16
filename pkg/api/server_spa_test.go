package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestExternalFrontendRoutes(t *testing.T) {
	dir := t.TempDir()
	const html = "<!doctype html><div id=\"app\"></div>"
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte(html), 0644); err != nil {
		t.Fatal(err)
	}
	server := &Server{frontendPath: dir}
	router := gin.New()
	router.NoRoute(server.serveSPA)
	for _, path := range []string{"/", "/projects/42", "/songs?search=abc"} {
		res := httptest.NewRecorder()
		router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, path, nil))
		if res.Code != http.StatusOK || res.Body.String() != html {
			t.Errorf("%s returned %d %q", path, res.Code, res.Body.String())
		}
	}
	res := httptest.NewRecorder()
	router.ServeHTTP(res, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	if res.Code != http.StatusNotFound || res.Body.String() == html {
		t.Error("unknown API routes must not return the frontend")
	}
}
