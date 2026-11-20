package server

import (
	"encoding/json"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGroupStorePersists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sub", "groups.json")
	s, err := OpenGroupStore(path)
	if err != nil {
		t.Fatal(err)
	}
	g, err := s.Create(Group{Name: "  Work  ", Members: []string{"b", "a", "b", " "}})
	if err != nil {
		t.Fatal(err)
	}
	if g.Name != "Work" || !slices.Equal(g.Members, []string{"a", "b"}) || g.Source != "manual" || g.ID == "" {
		t.Errorf("created %+v", g)
	}
	if _, err := s.Update(g.ID, Group{Name: "Renamed", Members: []string{"c"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Create(Group{Name: ""}); err == nil {
		t.Error("a group with no name was created")
	}

	again, err := OpenGroupStore(path)
	if err != nil {
		t.Fatal(err)
	}
	list := again.List()
	if len(list) != 1 || list[0].Name != "Renamed" || !slices.Equal(list[0].Members, []string{"c"}) {
		t.Errorf("after reopen: %+v", list)
	}
	if err := again.Delete(g.ID); err != nil {
		t.Fatal(err)
	}
	if err := again.Delete(g.ID); err != errNoGroup {
		t.Errorf("a second delete gives %v", err)
	}
}

func TestGroupAPIRefusesCrossSiteWrites(t *testing.T) {
	s, _ := newServer(t)
	h := s.Handler()
	post := func(contentType, site, body string) int {
		req := httptest.NewRequest("POST", "/api/groups", strings.NewReader(body))
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if site != "" {
			req.Header.Set("Sec-Fetch-Site", site)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Code
	}
	if code := post("text/plain", "", `{"name":"x"}`); code != 415 {
		t.Errorf("text/plain gives %d, want 415", code)
	}
	if code := post("application/json", "cross-site", `{"name":"x"}`); code != 403 {
		t.Errorf("cross-site gives %d, want 403", code)
	}
	if code := post("application/json", "same-origin", `{"name":"x","members":["corp/ci/fix-it"]}`); code != 201 {
		t.Errorf("same-origin gives %d, want 201", code)
	}
	rec := get(t, h, "/api/groups")
	var got struct{ Groups []Group }
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil || len(got.Groups) != 1 {
		t.Errorf("groups %+v, %v", got, err)
	}
}

func TestEachTrackerHasItsOwnGroupsFile(t *testing.T) {
	a := GroupsPath("/config", "/home/alice/notes/issues")
	b := GroupsPath("/config", "/home/alice/widgets/issues")
	if a == b {
		t.Errorf("two trackers share the groups file %s", a)
	}
	if filepath.Dir(a) != filepath.Join("/config", "groups") || !strings.HasPrefix(filepath.Base(a), "notes-") {
		t.Errorf("groups file %s", a)
	}
	if again := GroupsPath("/config", "/home/alice/notes/issues/"); again != a {
		t.Errorf("a trailing slash gives %s, not %s", again, a)
	}
}
