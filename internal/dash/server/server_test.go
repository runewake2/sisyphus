package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/runewake2/sisyphus/internal/dash/tracker"
)

func newServer(t *testing.T) (*Server, string) {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "open", "corp", "ci")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	body := "---\ntitle: Fix it\nstate: open\n---\n\n# Fix it\n\n## Summary\n\nDo the **thing**.\n"
	if err := os.WriteFile(filepath.Join(dir, "fix-it.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := NewStore(root, 0)
	if err != nil {
		t.Fatal(err)
	}
	groups, err := OpenGroupStore(filepath.Join(t.TempDir(), "groups.json"))
	if err != nil {
		t.Fatal(err)
	}
	assets := fstest.MapFS{"index.html": {Data: []byte("<!doctype html>app")}, "assets/app.js": {Data: []byte("js")}}
	return &Server{Store: store, Groups: groups, Renderer: tracker.NewRenderer("notes"), Assets: assets}, root
}

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", path, nil))
	return rec
}

func TestIssueByFullNameWithSlashes(t *testing.T) {
	s, _ := newServer(t)
	rec := get(t, s.Handler(), "/api/issue/corp/ci/fix-it")
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got struct {
		Name     string            `json:"name"`
		Sections []tracker.Section `json:"sections"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Name != "corp/ci/fix-it" || len(got.Sections) != 1 || !strings.Contains(got.Sections[0].HTML, "<strong>thing</strong>") {
		t.Errorf("got %+v", got)
	}
	if rec := get(t, s.Handler(), "/api/issue/nothing-here"); rec.Code != 404 {
		t.Errorf("a missing issue gives %d, want 404", rec.Code)
	}
}

func TestStoreReloadsWhenFilesChange(t *testing.T) {
	s, root := newServer(t)
	if n := len(s.Store.Get().Issues); n != 1 {
		t.Fatalf("got %d issues", n)
	}
	path := filepath.Join(root, "open", "corp", "ci", "second-one.md")
	if err := os.WriteFile(path, []byte("---\ntitle: Second\nstate: open\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	time.Sleep(time.Millisecond)
	if n := len(s.Store.Get().Issues); n != 2 {
		t.Errorf("after a new file, got %d issues, want 2", n)
	}
}

func TestUnknownPathsServeTheApp(t *testing.T) {
	s, _ := newServer(t)
	if rec := get(t, s.Handler(), "/some/route"); rec.Code != 200 || !strings.Contains(rec.Body.String(), "app") {
		t.Errorf("status %d body %q", rec.Code, rec.Body)
	}
	if rec := get(t, s.Handler(), "/assets/app.js"); !strings.Contains(rec.Header().Get("Cache-Control"), "immutable") {
		t.Errorf("a hashed asset has Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
}
