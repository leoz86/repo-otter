package app

import (
	"context"
	"fmt"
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

func TestAnalyzeRootNestedGroupedProjects(t *testing.T) {
	root := t.TempDir()
	// Grouped subdirectories containing nested projects + sibling plain file.
	write(t, filepath.Join(root, "company", "web", "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(root, "company", "web", "index.ts"), strings.Repeat("a", 500))
	write(t, filepath.Join(root, "company", "web", "node_modules", "pkg", "a.js"), strings.Repeat("b", 2000))
	write(t, filepath.Join(root, "company", "api", "go.mod"), "module example.com/api\n")
	write(t, filepath.Join(root, "company", "api", "main.go"), strings.Repeat("c", 400))
	write(t, filepath.Join(root, "company", "readme.txt"), strings.Repeat("d", 100))

	service, st := newTestService(t)
	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 1,
		func(model.Project) error { return nil }); err != nil {
		t.Fatal(err)
	}

	analysis, err := service.AnalyzeRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(analysis.Entries) != 1 || analysis.Entries[0].Name != "company" {
		t.Fatalf("entries = %+v, want [company]", analysis.Entries)
	}
	expected := int64(len(`{"name":"web"}`) + 500 + 2000 + len("module example.com/api\n") + 400 + 100)
	if analysis.Total != expected {
		t.Errorf("total = %d, want %d", analysis.Total, expected)
	}
	// Categories should include deps from the nested project.
	foundDeps := false
	for _, s := range analysis.ByCategory {
		if s.Name == model.ClassDeps && s.Size == 2000 {
			foundDeps = true
		}
	}
	if !foundDeps {
		t.Errorf("expected nested project deps slice of 2000 in ByCategory, got %+v", analysis.ByCategory)
	}
}

func TestIncrementalScanReusesCacheAndDetectsEdits(t *testing.T) {
	root := t.TempDir()
	projDir := filepath.Join(root, "app")
	write(t, filepath.Join(projDir, "package.json"), `{"name":"app"}`)
	write(t, filepath.Join(projDir, "README.md"), "# My App\n\n"+strings.Repeat("body ", 4000))
	write(t, filepath.Join(projDir, "src", "index.ts"), strings.Repeat("x", 300))
	write(t, filepath.Join(projDir, "node_modules", "lib", "index.js"), strings.Repeat("y", 4096))

	service, st := newTestService(t)
	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}

	var first []model.Project
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 1,
		func(p model.Project) error { first = append(first, p); return nil }); err != nil {
		t.Fatal(err)
	}
	if len(first) != 1 {
		t.Fatalf("first scan = %d, want 1", len(first))
	}
	if first[0].Readme != "" {
		t.Errorf("scan should not load full README body, got len=%d", len(first[0].Readme))
	}
	if first[0].ReadmeTitle != "My App" {
		t.Errorf("ReadmeTitle = %q, want My App", first[0].ReadmeTitle)
	}
	if len(first[0].DirStamps) == 0 {
		t.Error("expected DirStamps to be recorded for incremental reuse")
	}

	// Second scan (incremental) should produce identical sizes.
	var second []model.Project
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 2,
		func(p model.Project) error { second = append(second, p); return nil }); err != nil {
		t.Fatal(err)
	}
	if second[0].TotalSize != first[0].TotalSize || second[0].DepSize != 4096 {
		t.Errorf("incremental scan mismatch: got total=%d dep=%d, want total=%d dep=4096",
			second[0].TotalSize, second[0].DepSize, first[0].TotalSize)
	}

	// Add a new package under node_modules -> stamp changes -> DepSize updates.
	write(t, filepath.Join(projDir, "node_modules", "lib2", "index.js"), strings.Repeat("z", 1024))
	var third []model.Project
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 3,
		func(p model.Project) error { third = append(third, p); return nil }); err != nil {
		t.Fatal(err)
	}
	if third[0].DepSize != 4096+1024 {
		t.Errorf("DepSize after adding package = %d, want %d", third[0].DepSize, 4096+1024)
	}
}

func TestScan500ProjectsPerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping 500-project scale test in -short mode")
	}
	root := t.TempDir()
	const count = 500
	groups := []string{"company", "oss", "tools", "experiments", "archive"}
	for i := 0; i < count; i++ {
		dir := filepath.Join(root, groups[i%len(groups)], fmt.Sprintf("proj-%03d", i))
		write(t, filepath.Join(dir, "package.json"), fmt.Sprintf(`{"name":"proj-%03d","dependencies":{"react":"^19.0.0"}}`, i))
		write(t, filepath.Join(dir, "README.md"), fmt.Sprintf("# Project %03d\n\nSummary.\n", i))
		write(t, filepath.Join(dir, "src", "index.ts"), strings.Repeat("export const x = 1;\n", 10))
		// Give each project a node_modules subtree with multiple files.
		for j := 0; j < 8; j++ {
			write(t, filepath.Join(dir, "node_modules", fmt.Sprintf("pkg-%d", j), "index.js"), strings.Repeat("a", 512))
		}
		// Make 100 of them real git repos.
		if i%5 == 0 {
			repo, err := git.PlainInit(dir, false)
			if err != nil {
				t.Fatal(err)
			}
			write(t, filepath.Join(dir, ".gitignore"), "node_modules/\n")
			wt, err := repo.Worktree()
			if err != nil {
				t.Fatal(err)
			}
			_, _ = wt.Add("package.json")
			_, _ = wt.Add(".gitignore")
			h, err := wt.Commit("init", &git.CommitOptions{
				Author: &object.Signature{Name: "Dev", Email: "dev@example.com", When: time.Now()},
			})
			if err != nil {
				t.Fatal(err)
			}
			_, _ = repo.CreateRemote(&config.RemoteConfig{
				Name: "origin",
				URLs: []string{fmt.Sprintf("https://github.com/org/proj-%03d.git", i)},
			})
			_ = repo.Storer.SetReference(plumbing.NewHashReference(
				plumbing.NewRemoteReferenceName("origin", "master"), h,
			))
		}
	}

	service, st := newTestService(t)
	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}

	coldStart := time.Now()
	coldCount := 0
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 1,
		func(model.Project) error { coldCount++; return nil }); err != nil {
		t.Fatal(err)
	}
	coldDur := time.Since(coldStart)
	if coldCount != count {
		t.Fatalf("cold scan found %d, want %d", coldCount, count)
	}

	warmStart := time.Now()
	warmCount := 0
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 3}, 2,
		func(model.Project) error { warmCount++; return nil }); err != nil {
		t.Fatal(err)
	}
	warmDur := time.Since(warmStart)
	if warmCount != count {
		t.Fatalf("warm scan found %d, want %d", warmCount, count)
	}
	t.Logf("500 projects (100 git repos + 4000 node_modules files + grouped AnalyzeRoot): cold=%s, incremental=%s", coldDur, warmDur)
}

func TestScanOverlappingRootsDeduplicatesEmitCacheAndReclaim(t *testing.T) {
	service, st := newTestService(t)

	parent := t.TempDir()
	child := filepath.Join(parent, "team")
	proj := filepath.Join(child, "api")
	write(t, filepath.Join(proj, "go.mod"), "module example.com/api\n")
	write(t, filepath.Join(proj, "main.go"), "package main\nfunc main() {}\n")
	write(t, filepath.Join(parent, "web", "package.json"), `{"name":"web"}`)

	// Initialize git with a remote so findDuplicates would flag duplicate entries if not deduplicated.
	repo, err := git.PlainInit(proj, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.CreateRemote(&config.RemoteConfig{
		Name: "origin",
		URLs: []string{"https://github.com/acme/api.git"},
	}); err != nil {
		t.Fatal(err)
	}

	// User adds both the parent directory and a nested subdirectory as scan roots.
	if _, err := st.AddRoot(parent); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRoot(child); err != nil {
		t.Fatal(err)
	}

	var emitted []model.Project
	if err := service.scanProjects(context.Background(), model.ScanOptions{MaxDepth: 4}, 1,
		func(p model.Project) error {
			emitted = append(emitted, p)
			return nil
		}); err != nil {
		t.Fatal(err)
	}
	if len(emitted) != 2 {
		t.Fatalf("emitted %d projects, want 2 (no duplicates across overlapping roots): %+v", len(emitted), emitted)
	}

	cached := service.CachedProjects()
	if len(cached) != 2 {
		t.Fatalf("CachedProjects returned %d projects, want 2", len(cached))
	}

	byRoot := service.projectsByRoot()
	if len(byRoot) != 2 {
		t.Fatalf("projectsByRoot returned %d projects, want 2", len(byRoot))
	}
	if dups := findDuplicates(byRoot); len(dups) != 0 {
		t.Fatalf("findDuplicates falsely flagged overlapping root project as duplicate: %+v", dups)
	}
}
