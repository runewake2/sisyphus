// Package server serves the tracker as a JSON API and serves the dashboard front end.
package server

import (
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/runewake2/sisyphus/internal/dash/tracker"
)

// Store holds the newest tracker snapshot. It builds a new snapshot when the issue files change or
// when main moves, and never changes a snapshot that a reader can hold.
type Store struct {
	root     string
	interval time.Duration

	mu      sync.Mutex
	current *tracker.Tracker
	history *tracker.History
	files   string
	checked time.Time
}

// NewStore loads the tracker at root. Later calls to Get check for changes at most once per interval.
func NewStore(root string, interval time.Duration) (*Store, error) {
	s := &Store{root: root, interval: interval}
	if err := s.reload(); err != nil {
		return nil, err
	}
	return s, nil
}

// Get returns the current snapshot. A failed reload keeps the previous snapshot, so that a file
// that is half written does not take the dashboard down.
func (s *Store) Get() *tracker.Tracker {
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Since(s.checked) >= s.interval {
		if err := s.reload(); err != nil {
			log.Printf("reload %s: %v", s.root, err)
		}
	}
	return s.current
}

func (s *Store) reload() error {
	s.checked = time.Now()
	files, err := tracker.Signature(s.root)
	if err != nil {
		return err
	}
	ref := tracker.HistoryRef(s.root)
	if s.current != nil && files == s.files && s.history != nil && ref == s.history.Ref {
		return nil
	}
	t, err := tracker.Load(s.root)
	if err != nil {
		return err
	}
	if s.history == nil || s.history.Ref != ref {
		h, err := tracker.ReadHistory(s.root, ref)
		if err != nil {
			log.Printf("read history of %s: %v", s.root, err)
			h = &tracker.History{Ref: ref}
		}
		s.history = h
	}
	t.ApplyHistory(s.history)
	t.Version = files + "-" + ref
	s.current, s.files = t, files
	return nil
}

// Server is the dashboard HTTP handler.
type Server struct {
	Store    *Store
	Groups   *GroupStore
	Renderer *tracker.Renderer
	// Assets is the built front end. A path that is not a file serves index.html.
	Assets fs.FS
}

// Handler returns the routes of the dashboard.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/tracker", s.serveTracker)
	mux.HandleFunc("GET /api/version", s.serveVersion)
	mux.HandleFunc("GET /api/issue/{name...}", s.serveIssue)
	mux.HandleFunc("GET /api/groups", s.serveGroups)
	mux.HandleFunc("POST /api/groups", sameOrigin(s.createGroup))
	mux.HandleFunc("PUT /api/groups/{id}", sameOrigin(s.updateGroup))
	mux.HandleFunc("DELETE /api/groups/{id}", sameOrigin(s.deleteGroup))
	mux.Handle("GET /", s.assets())
	return mux
}

func (s *Server) serveTracker(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, s.Store.Get())
}

func (s *Server) serveVersion(w http.ResponseWriter, r *http.Request) {
	t := s.Store.Get()
	writeJSON(w, map[string]any{"version": t.Version, "loadedAt": t.LoadedAt})
}

type issueResponse struct {
	*tracker.Issue
	Sections []tracker.Section   `json:"sections"`
	Criteria []tracker.Criterion `json:"criteria"`
	Scripts  []tracker.Script    `json:"scripts"`
	Notes    []tracker.Note      `json:"notes"`
	Events   []tracker.Event     `json:"events"`
}

func (s *Server) serveIssue(w http.ResponseWriter, r *http.Request) {
	t := s.Store.Get()
	issue := t.Issue(r.PathValue("name"))
	if issue == nil {
		http.Error(w, "no such issue", http.StatusNotFound)
		return
	}
	criteria := issue.Criteria()
	if criteria == nil {
		criteria = []tracker.Criterion{}
	}
	scripts := issue.Scripts()
	if scripts == nil {
		scripts = []tracker.Script{}
	}
	notes := tracker.Notes(t.Body(issue))
	for i := range notes {
		notes[i].HTML = s.Renderer.Render(t, notes[i].Markdown)
	}
	events := []tracker.Event{}
	for _, e := range t.Events {
		if e.Issue == issue.Name {
			events = append(events, e)
		}
	}
	writeJSON(w, issueResponse{
		Issue: issue, Sections: s.Renderer.Sections(t, issue), Criteria: criteria, Scripts: scripts,
		Notes: append([]tracker.Note{}, notes...), Events: events,
	})
}

func (s *Server) assets() http.Handler {
	files := http.FileServerFS(s.Assets)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/")
		if path != "" {
			if _, err := fs.Stat(s.Assets, path); err == nil {
				if strings.HasPrefix(path, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				}
				files.ServeHTTP(w, r)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeFileFS(w, r, s.Assets, "index.html")
	})
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("write json: %v", err)
	}
}
