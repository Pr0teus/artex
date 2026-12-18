package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"testing"
)

func TestApplyBrowserOutputEnv(t *testing.T) {
	env := map[string]string{}
	applyBrowserOutputEnv([]string{"@playwright/mcp", "--headless"}, env, "/data/work")
	if got := env["PLAYWRIGHT_MCP_OUTPUT_DIR"]; got != filepath.Join("/data/work", "browser") {
		t.Fatalf("output dir = %q", got)
	}
	if env["PLAYWRIGHT_MCP_FILE_PATHS"] != "absolute" {
		t.Fatalf("file paths = %q", env["PLAYWRIGHT_MCP_FILE_PATHS"])
	}

	// A user's own settings win.
	env = map[string]string{"PLAYWRIGHT_MCP_FILE_PATHS": "relative"}
	applyBrowserOutputEnv([]string{"@playwright/mcp", "--output-dir=/mine"}, env, "/data/work")
	if _, set := env["PLAYWRIGHT_MCP_OUTPUT_DIR"]; set {
		t.Fatalf("output dir should not be set when --output-dir is given: %v", env)
	}
	if env["PLAYWRIGHT_MCP_FILE_PATHS"] != "relative" {
		t.Fatalf("user file-paths value overwritten: %v", env)
	}
}

func TestWorkspaceMedia(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	png := []byte("\x89PNG\r\n\x1a\nfake")
	if err := os.MkdirAll(filepath.Join(root, "browser"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{filepath.Join(root, "browser", "page.png"), filepath.Join(outside, "x.png")} {
		if err := os.WriteFile(p, png, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "notes.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	s := &Server{m: &Manager{dir: root}}

	get := func(p string) *httptest.ResponseRecorder {
		rec := httptest.NewRecorder()
		s.wsMedia(rec, httptest.NewRequest(http.MethodGet, "/api/workspace/media?path="+url.QueryEscape(p), nil))
		return rec
	}

	for _, p := range []string{"browser/page.png", filepath.Join(root, "browser", "page.png")} {
		rec := get(p)
		if rec.Code != 200 {
			t.Fatalf("%s: status %d %s", p, rec.Code, rec.Body)
		}
		if ct := rec.Header().Get("Content-Type"); ct != "image/png" {
			t.Fatalf("%s: content-type %q", p, ct)
		}
		if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("%s: missing nosniff", p)
		}
	}
	cases := map[string]int{
		filepath.Join(outside, "x.png"):           400, // absolute path outside the work dir
		"../" + filepath.Base(outside) + "/x.png": 404, // traversal is re-rooted inside the work dir
		"notes.txt":        415,
		"browser/none.png": 404,
		"":                 400,
	}
	for p, want := range cases {
		if rec := get(p); rec.Code != want {
			t.Fatalf("%q: status %d, want %d", p, rec.Code, want)
		}
	}
}
