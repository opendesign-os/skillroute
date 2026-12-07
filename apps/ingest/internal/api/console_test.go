package api

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestConsole(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"index.html": "<!doctype html>", "assets/app.js": "console.log(1)", "favicon.svg": "<svg/>"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("api")) })
	handler := Console(dir, api)
	cases := []struct {
		method, path, accept, body, cache string
	}{
		{http.MethodGet, "/", "text/html,application/xhtml+xml", "<!doctype html>", "no-cache"},
		{http.MethodGet, "/skills/acme%2Fbilling%2Frefunds", "text/html", "<!doctype html>", "no-cache"},
		{http.MethodGet, "/skills", "application/json", "api", ""},
		{http.MethodPost, "/skills", "text/html", "api", ""},
		{http.MethodGet, "/assets/app.js", "*/*", "console.log(1)", "public, max-age=31536000, immutable"},
		{http.MethodGet, "/favicon.svg", "*/*", "<svg/>", ""},
		{http.MethodGet, "/docs", "text/html", "api", ""},
		{http.MethodGet, "/openapi.json", "text/html", "api", ""},
		{http.MethodGet, "/../index.html", "application/json", "api", ""},
	}
	for _, c := range cases {
		request := httptest.NewRequest(c.method, c.path, nil)
		request.Header.Set("Accept", c.accept)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if got := recorder.Body.String(); got != c.body {
			t.Errorf("%s %s (%s) = %q, want %q", c.method, c.path, c.accept, got, c.body)
		}
		if got := recorder.Header().Get("Cache-Control"); got != c.cache {
			t.Errorf("%s %s cache = %q, want %q", c.method, c.path, got, c.cache)
		}
		if recorder.Header().Get("Vary") != "Accept" {
			t.Errorf("%s %s has no Vary: Accept", c.method, c.path)
		}
	}
	if Console("", api) == nil {
		t.Fatal("empty directory should keep the API handler")
	}
}
