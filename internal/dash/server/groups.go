package server

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

// Group is a named set of issues that the user keeps. Members are full issue names; a member that no
// longer names an issue stays, so that a group survives an issue that is missing for a moment.
type Group struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Members []string `json:"members"`
	// Source tells where the group came from: "manual", or the kind of the proposal that was kept.
	Source  string `json:"source"`
	Created string `json:"created"`
}

// GroupStore keeps the groups in one JSON file. It is the only file that the dashboard writes.
type GroupStore struct {
	path string

	mu     sync.Mutex
	groups []Group
}

// GroupsPath is the groups file of the tracker in issues, below dir. Each tracker has its own file,
// because a group holds issue names, and two repos can have issues with the same name.
func GroupsPath(dir, issues string) string {
	if abs, err := filepath.Abs(issues); err == nil {
		issues = abs
	}
	sum := sha256.Sum256([]byte(issues))
	return filepath.Join(dir, "groups", filepath.Base(filepath.Dir(issues))+"-"+hex.EncodeToString(sum[:4])+".json")
}

// OpenGroupStore reads the groups at path. A missing file is an empty store.
func OpenGroupStore(path string) (*GroupStore, error) {
	s := &GroupStore{path: path}
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		Groups []Group `json:"groups"`
	}
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	s.groups = file.Groups
	return s, nil
}

// List returns a copy of the groups, in the order that they were created.
func (s *GroupStore) List() []Group {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Group, len(s.groups))
	for i, g := range s.groups {
		g.Members = slices.Clone(g.Members)
		out[i] = g
	}
	return out
}

// Create adds a group and returns it with its new ID.
func (s *GroupStore) Create(g Group) (Group, error) {
	if err := clean(&g); err != nil {
		return Group{}, err
	}
	var id [6]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Group{}, err
	}
	g.ID = hex.EncodeToString(id[:])
	g.Created = time.Now().UTC().Format(time.RFC3339)
	if g.Source == "" {
		g.Source = "manual"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	next := append(slices.Clone(s.groups), g)
	if err := s.save(next); err != nil {
		return Group{}, err
	}
	s.groups = next
	return g, nil
}

// errNoGroup is the error for an ID that names no group.
var errNoGroup = errors.New("no such group")

// Update replaces the name and members of the group with this ID.
func (s *GroupStore) Update(id string, g Group) (Group, error) {
	if err := clean(&g); err != nil {
		return Group{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i := slices.IndexFunc(s.groups, func(x Group) bool { return x.ID == id })
	if i < 0 {
		return Group{}, errNoGroup
	}
	next := slices.Clone(s.groups)
	next[i].Name, next[i].Members = g.Name, g.Members
	if err := s.save(next); err != nil {
		return Group{}, err
	}
	s.groups = next
	return next[i], nil
}

// Delete removes the group with this ID.
func (s *GroupStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := slices.DeleteFunc(slices.Clone(s.groups), func(x Group) bool { return x.ID == id })
	if len(next) == len(s.groups) {
		return errNoGroup
	}
	if err := s.save(next); err != nil {
		return err
	}
	s.groups = next
	return nil
}

func clean(g *Group) error {
	g.Name = strings.TrimSpace(g.Name)
	if g.Name == "" {
		return errors.New("a group needs a name")
	}
	var members []string
	for _, m := range g.Members {
		if m = strings.TrimSpace(m); m != "" && !slices.Contains(members, m) {
			members = append(members, m)
		}
	}
	slices.Sort(members)
	g.Members = members
	if g.Members == nil {
		g.Members = []string{}
	}
	return nil
}

// save writes the file through a rename, so that a crash leaves the old file or the new one.
func (s *GroupStore) save(groups []Group) error {
	raw, err := json.MarshalIndent(struct {
		Groups []Group `json:"groups"`
	}{groups}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".groups-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(append(raw, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), s.path)
}

func (s *Server) serveGroups(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, map[string]any{"groups": s.Groups.List()})
}

func (s *Server) createGroup(w http.ResponseWriter, r *http.Request) {
	var g Group
	if !readJSON(w, r, &g) {
		return
	}
	created, err := s.Groups.Create(g)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusCreated)
	writeJSON(w, created)
}

func (s *Server) updateGroup(w http.ResponseWriter, r *http.Request) {
	var g Group
	if !readJSON(w, r, &g) {
		return
	}
	updated, err := s.Groups.Update(r.PathValue("id"), g)
	if errors.Is(err, errNoGroup) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, updated)
}

func (s *Server) deleteGroup(w http.ResponseWriter, r *http.Request) {
	if err := s.Groups.Delete(r.PathValue("id")); errors.Is(err, errNoGroup) {
		http.Error(w, err.Error(), http.StatusNotFound)
	} else if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	} else {
		w.WriteHeader(http.StatusNoContent)
	}
}

// sameOrigin refuses a write that another site's page sends to this local server. A browser sends
// Sec-Fetch-Site on every request, and a form or no-cors fetch from another site cannot set
// Content-Type to application/json.
func sameOrigin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if site := r.Header.Get("Sec-Fetch-Site"); site != "" && site != "same-origin" && site != "none" {
			http.Error(w, "cross-site request refused", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodDelete {
			if mt, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); mt != "application/json" {
				http.Error(w, "the body must be application/json", http.StatusUnsupportedMediaType)
				return
			}
		}
		next(w, r)
	}
}

func readJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err == nil {
		err = json.Unmarshal(body, v)
	}
	if err != nil {
		http.Error(w, "bad JSON: "+err.Error(), http.StatusBadRequest)
		return false
	}
	return true
}
