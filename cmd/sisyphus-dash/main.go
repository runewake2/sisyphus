// Command sisyphus-dash serves a web dashboard for a sisyphus issue tracker.
package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/runewake2/sisyphus/internal/dash/server"
	"github.com/runewake2/sisyphus/internal/dash/tracker"
)

//go:embed all:web/dist
var dist embed.FS

func main() {
	home, _ := os.UserHomeDir()
	config, err := os.UserConfigDir()
	if err != nil {
		config = filepath.Join(home, ".config")
	}
	var (
		addr   = flag.String("addr", "127.0.0.1:8484", "the address to listen on")
		issues = flag.String("issues", filepath.Join(home, "notes", "issues"), "the sisyphus issues directory")
		vault  = flag.String("vault", "notes", "the Obsidian vault name for links to notes that are not issues")
		assets = flag.String("assets", "", "serve the front end from this directory instead of the embedded build")
		poll   = flag.Duration("poll", 2*time.Second, "how often to check the issues directory for changes")
		groups = flag.String("groups", "", "the file that holds the issue groups (default: a file for each tracker below "+filepath.Join(config, "sisyphus-dash", "groups")+")")
	)
	flag.Parse()

	store, err := server.NewStore(*issues, *poll)
	if err != nil {
		log.Fatalf("load %s: %v", *issues, err)
	}
	if *groups == "" {
		*groups = server.GroupsPath(filepath.Join(config, "sisyphus-dash"), *issues)
	}
	groupStore, err := server.OpenGroupStore(*groups)
	if err != nil {
		log.Fatalf("open groups: %v", err)
	}
	var files fs.FS
	if *assets != "" {
		files = os.DirFS(*assets)
	} else if files, err = fs.Sub(dist, "web/dist"); err != nil {
		log.Fatal(err)
	}
	s := &server.Server{Store: store, Groups: groupStore, Renderer: tracker.NewRenderer(*vault), Assets: files}
	log.Printf("sisyphus-dash: %d issues from %s on http://%s", len(store.Get().Issues), *issues, *addr)
	log.Fatal(http.ListenAndServe(*addr, s.Handler()))
}
