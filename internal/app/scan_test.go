package app

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
)

// write makes a file, with the folders it is in.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFolderAnalysis(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "web", "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(root, "web", "index.js"), strings.Repeat("x", 500))
	write(t, filepath.Join(root, "notes", "todo.txt"), strings.Repeat("y", 300))

	service, _ := newTestService(t)

	// The scan remembers the projects it found.
	dirs, _ := project.Find(root, 2, false, nil)
	for _, dir := range dirs {
		p := project.Measure(dir, model.ScanOptions{MaxDepth: 2})
		service.remember(p)
	}

	analysis, err := service.AnalyzeRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Entries) != 2 {
		t.Fatalf("entries = %d, want 2", len(analysis.Entries))
	}
	if analysis.Entries[0].Name != "web" || !analysis.Entries[0].IsProject {
		t.Errorf("first entry = %+v, want the project web", analysis.Entries[0])
	}
	if analysis.Entries[1].Name != "notes" || analysis.Entries[1].IsProject {
		t.Errorf("second entry = %+v, want the plain directory notes", analysis.Entries[1])
	}
	if analysis.Total != 814 {
		t.Errorf("total = %d, want 814", analysis.Total)
	}
}

func TestScanStopsWhenCanceled(t *testing.T) {
	service, st := newTestService(t)

	root := t.TempDir()
	write(t, filepath.Join(root, "web", "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(root, "web", "index.js"), strings.Repeat("x", 100))

	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	// A scan that was stopped is not a failure.
	err := service.scanProjects(ctx, model.ScanOptions{MaxDepth: 3}, 1, func(model.Project) error { return nil })
	if err == nil {
		t.Error("a stopped scan should report that it was stopped")
	}
}

func TestScanProjects(t *testing.T) {
	service, st := newTestService(t)

	root := t.TempDir()
	write(t, filepath.Join(root, "web", "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(root, "web", "index.js"), strings.Repeat("x", 500))
	write(t, filepath.Join(root, "api", "go.mod"), "module example.com/api\n\ngo 1.27.4\n")

	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}

	var found []model.Project
	err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 1,
		func(p model.Project) error {
			found = append(found, p)
			return nil
		})
	if err != nil {
		t.Fatal(err)
	}
	if len(found) != 2 {
		t.Fatalf("found %d projects, want 2", len(found))
	}
	if found[0].Name != "api" && found[1].Name != "api" {
		t.Errorf("the Go project was not found: %v", found)
	}
}

func TestScanKeepsResultsAndTellsChanges(t *testing.T) {
	service, st := newTestService(t)

	root := t.TempDir()
	write(t, filepath.Join(root, "web", "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(root, "web", "index.js"), strings.Repeat("x", 500))
	write(t, filepath.Join(root, "api", "go.mod"), "module example.com/api\n\ngo 1.27.4\n")

	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}

	run := func() []model.Project {
		var found []model.Project
		if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 1,
			func(p model.Project) error {
				found = append(found, p)
				return nil
			}); err != nil {
			t.Fatal(err)
		}
		return found
	}

	run()
	// What the scan found is kept, so the app can show it without
	// scanning again.
	cached := service.CachedProjects()
	if len(cached) != 2 {
		t.Fatalf("cached %d projects, want 2", len(cached))
	}
	if len(service.cachedProjects(root)) != 2 {
		t.Error("the scan of the directory was not kept")
	}
	// The space of the directory is worked out during the scan.
	for _, cache := range st.CachedScans() {
		if cache.Path == root && cache.Folder == nil {
			t.Error("the space of the directory was not worked out")
		}
	}

	// Nothing changed, so there is nothing to tell.
	if diff := service.LastDiff(); !diff.IsEmpty() {
		t.Errorf("the first scan reported changes: %+v", diff)
	}

	// A project grows, and another is gone.
	write(t, filepath.Join(root, "web", "index.js"), strings.Repeat("x", 9000))
	if err := os.Remove(filepath.Join(root, "api", "go.mod")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(root, "cli", "Cargo.toml"), "name = \"cli\"\n")

	run()
	diff := service.LastDiff()
	if len(diff.Added) != 1 || diff.Added[0] != "cli" {
		t.Errorf("added = %v, want [cli]", diff.Added)
	}
	if len(diff.Removed) != 1 || diff.Removed[0] != "api" {
		t.Errorf("removed = %v, want [api]", diff.Removed)
	}
	if len(diff.Grown) != 1 || diff.Grown[0].Name != "web" {
		t.Errorf("grown = %v, want [web]", diff.Grown)
	}
}

func TestScanKeepsExistingRootAndDropsMissingOne(t *testing.T) {
	service, st := newTestService(t)

	there := t.TempDir()
	write(t, filepath.Join(there, "web", "package.json"), `{"name":"web"}`)
	if _, err := st.AddRoot(there); err != nil {
		t.Fatal(err)
	}
	gone := filepath.Join(t.TempDir(), "not-here")
	if _, err := st.AddRoot(gone); err != nil {
		t.Fatal(err)
	}

	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 2}, 1,
		func(model.Project) error { return nil }); err != nil {
		t.Fatal(err)
	}

	// The directory that is there stays.
	var kept []string
	for _, root := range st.Roots() {
		kept = append(kept, root.Path)
	}
	if len(kept) != 1 || kept[0] != there {
		t.Errorf("roots = %v, want only %q", kept, there)
	}
	// The one that is gone is taken out, so that it does not make every
	// scan fail.
	if len(st.CachedScans()) != 1 {
		t.Errorf("kept %d scans, want 1", len(st.CachedScans()))
	}
}

func TestServiceReadsAndKeepsTheState(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("one"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("a.txt"); err != nil {
		t.Fatal(err)
	}
	first, err := worktree.Commit("first", &git.CommitOptions{
		Author: &object.Signature{Name: "Ada", Email: "ada@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}
	// The project has a remote, as most of them have.
	if _, err := repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{"https://example.com/ada/first.git"},
	}); err != nil {
		t.Fatal(err)
	}
	// The remote has the first commit; the second one is only here.
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "master"), first,
	)); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("b.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Commit("second", &git.CommitOptions{
		Author: &object.Signature{Name: "Ada", Email: "ada@example.com", When: time.Now()},
	}); err != nil {
		t.Fatal(err)
	}

	// The scan reads the state of the repository as it goes.
	service, st := newTestService(t)
	if _, err := st.AddRoot(filepath.Dir(dir)); err != nil {
		t.Fatal(err)
	}
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 2}, 1,
		func(model.Project) error { return nil }); err != nil {
		t.Fatal(err)
	}
	cached := service.CachedProjects()
	if len(cached) != 1 {
		t.Fatalf("got %d projects, want 1", len(cached))
	}
	state := cached[0].State
	if state == nil {
		t.Fatal("the project has no state")
	}
	if state.Unpushed != 1 {
		t.Errorf("unpushed = %d, want 1", state.Unpushed)
	}
	if !state.NeedsAttention() {
		t.Error("the commit that is not pushed needs attention")
	}
}

func TestScanHandsOverTheNoteAndThePin(t *testing.T) {
	dir := t.TempDir()
	folders := filepath.Join(dir, "one")
	if err := os.MkdirAll(folders, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folders, "package.json"), []byte("{}"), 0o644); err != nil {
		t.Fatal(err)
	}

	service, st := newTestService(t)
	if _, err := st.AddRoot(dir); err != nil {
		t.Fatal(err)
	}
	if err := st.SetNote(folders, "记下的事"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPinned(folders, true); err != nil {
		t.Fatal(err)
	}

	cached := service.CachedProjects()
	if len(cached) != 0 {
		t.Fatalf("got %d projects before the scan, want 0", len(cached))
	}

	// The scan is run over the directory.
	ctx := context.Background()
	if err := service.scanProjects(ctx, model.ScanOptions{MaxDepth: 2}, 1, func(model.Project) error { return nil }); err != nil {
		t.Fatal(err)
	}

	cached = service.CachedProjects()
	if len(cached) != 1 {
		t.Fatalf("got %d projects, want 1", len(cached))
	}
	if cached[0].Note != "记下的事" {
		t.Errorf("note = %q, want 记下的事", cached[0].Note)
	}
	if !cached[0].Pinned {
		t.Error("the project should be pinned")
	}
}
