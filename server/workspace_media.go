package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// mediaTypes are the only file types /api/workspace/media serves inline.
var mediaTypes = map[string]string{
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".webp": "image/webp",
}

// wsResolveMedia accepts either a workspace-relative path or an absolute path that
// already sits inside the work dir (the browser MCP prints absolute paths). Any
// path outside the work dir is refused.
func (s *Server) wsResolveMedia(p string) (string, bool) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", false
	}
	base := filepath.Clean(s.m.dir)
	if filepath.IsAbs(p) {
		abs := filepath.Clean(p)
		if abs == base || !strings.HasPrefix(abs, base+string(os.PathSeparator)) {
			return "", false
		}
		return abs, true
	}
	return s.wsResolve(p)
}

// GET /api/workspace/media?path=<rel or abs inside the work dir> — serves an image
// inline (for <img> tags), unlike /download which forces an attachment. Only image
// types are served, with nosniff and a sandbox CSP so nothing in the file can run.
func (s *Server) wsMedia(w http.ResponseWriter, r *http.Request) {
	abs, ok := s.wsResolveMedia(r.URL.Query().Get("path"))
	if !ok {
		writeErr(w, 400, "invalid path")
		return
	}
	ctype, ok := mediaTypes[strings.ToLower(filepath.Ext(abs))]
	if !ok {
		writeErr(w, 415, "only png, jpeg and webp images are served here")
		return
	}
	f, err := os.Open(abs)
	if err != nil {
		writeErr(w, 404, "file does not exist")
		return
	}
	defer f.Close()
	fi, err := f.Stat()
	if err != nil || fi.IsDir() {
		writeErr(w, 404, "file does not exist")
		return
	}
	h := w.Header()
	h.Set("Content-Type", ctype)
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("Content-Security-Policy", "default-src 'none'; sandbox")
	h.Set("Cache-Control", "private, max-age=3600")
	http.ServeContent(w, r, filepath.Base(abs), fi.ModTime(), f)
}

// GET /api/tasks/{id}/screenshots?limit=N — the task's tool results that produced
// screenshots, newest first, with the image paths from each row's metadata.
func (s *Server) taskScreenshots(w http.ResponseWriter, r *http.Request) {
	t := s.m.ResolveTask(r.PathValue("id"))
	if t == nil || t.Store == nil {
		writeErr(w, 404, "task not found")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	rows, err := t.Store.ActivityScreenshots(limit)
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{"items": activityDTOs(rows)})
}
