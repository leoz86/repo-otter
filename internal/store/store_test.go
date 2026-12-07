package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/qiawen/repo-otter/internal/model"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func TestStoreKeepsTheNote(t *testing.T) {
	st := newTestStore(t)
	if err := st.SetNote("/a/one", "客户 A 的定制版"); err != nil {
		t.Fatal(err)
	}
	if note := st.Note("/a/one"); note != "客户 A 的定制版" {
		t.Errorf("note = %q, want 客户 A 的定制版", note)
	}
	// An empty note takes the note away.
	if err := st.SetNote("/a/one", "   "); err != nil {
		t.Fatal(err)
	}
	if note := st.Note("/a/one"); note != "" {
		t.Errorf("note = %q, want it to be gone", note)
	}
}

func TestStoreKeepsThePinnedProjects(t *testing.T) {
	st := newTestStore(t)
	if err := st.SetPinned("/a/one", true); err != nil {
		t.Fatal(err)
	}
	if !st.IsPinned("/a/one") {
		t.Error("the project should be pinned")
	}
	if err := st.SetPinned("/a/one", false); err != nil {
		t.Fatal(err)
	}
	if st.IsPinned("/a/one") {
		t.Error("the project should not be pinned any more")
	}
}

func TestStoreKeepsWhenAProjectWasOpened(t *testing.T) {
	st := newTestStore(t)
	if err := st.MarkOpened("/a/one"); err != nil {
		t.Fatal(err)
	}
	opened := st.OpenedPaths()
	if _, ok := opened["/a/one"]; !ok {
		t.Fatal("the project should be among the ones that were opened")
	}
	if time.Since(opened["/a/one"]) > time.Minute {
		t.Error("the time of the opening should be now")
	}
}

func TestStoreForgetsWhatIsUnderARemovedDirectory(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "workspace")
	inside := filepath.Join(root, "one")
	if err := st.SetNote(inside, "记下的事"); err != nil {
		t.Fatal(err)
	}
	if err := st.SetPinned(inside, true); err != nil {
		t.Fatal(err)
	}
	if err := st.MarkOpened(inside); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRoot(root); err != nil {
		t.Fatal(err)
	}
	if err := st.RemoveRoot(root); err != nil {
		t.Fatal(err)
	}
	if note := st.Note(inside); note != "" {
		t.Errorf("the note should be gone, got %q", note)
	}
	if st.IsPinned(inside) {
		t.Error("the project should not be pinned any more")
	}
	if len(st.OpenedPaths()) != 0 {
		t.Error("the project should not be among the ones that were opened")
	}
}

func TestStoreDeduplicatesSameRootViaSymlink(t *testing.T) {
	st := newTestStore(t)
	realDir := filepath.Join(t.TempDir(), "workspace")
	if err := os.MkdirAll(realDir, 0o755); err != nil {
		t.Fatal(err)
	}
	linkDir := filepath.Join(t.TempDir(), "workspace-link")
	if err := os.Symlink(realDir, linkDir); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	if _, err := st.AddRoot(realDir); err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRoot(linkDir); err != nil {
		t.Fatal(err)
	}
	if roots := st.Roots(); len(roots) != 1 {
		t.Fatalf("roots = %+v, want 1 root", roots)
	}
}

func TestStoreSelfHealsDuplicateRootsAndCachedProjects(t *testing.T) {
	dir := t.TempDir()
	rootDir := filepath.Join(t.TempDir(), "work")
	if err := os.MkdirAll(rootDir, 0o755); err != nil {
		t.Fatal(err)
	}
	projDir := filepath.Join(rootDir, "app")
	raw := storeFile{
		Roots: []string{rootDir, rootDir + string(filepath.Separator)},
		Scans: map[string]model.ScanCache{
			rootDir: {
				Path: rootDir,
				Projects: []model.Project{
					{Path: projDir, Name: "app", TotalSize: 100},
					{Path: projDir, Name: "app", TotalSize: 100},
				},
			},
		},
	}
	data, err := json.Marshal(raw)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "state.json"), data, 0o644); err != nil {
		t.Fatal(err)
	}

	st, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if roots := st.Roots(); len(roots) != 1 {
		t.Fatalf("roots = %+v, want 1", roots)
	}
	scans := st.CachedScans()
	if len(scans) != 1 || len(scans[0].Projects) != 1 {
		t.Fatalf("scans = %+v, want 1 scan with 1 project", scans)
	}
}

func TestStoreUpdateCachedProjectUpdatesAllOverlappingScans(t *testing.T) {
	st := newTestStore(t)
	parent := filepath.Join(t.TempDir(), "work")
	child := filepath.Join(parent, "team")
	proj := filepath.Join(child, "api")

	if err := st.SaveScan(model.ScanCache{
		Path:     parent,
		Projects: []model.Project{{Path: proj, Name: "api", TotalSize: 100}},
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveScan(model.ScanCache{
		Path:     child,
		Projects: []model.Project{{Path: proj, Name: "api", TotalSize: 100}},
	}); err != nil {
		t.Fatal(err)
	}

	if err := st.UpdateCachedProject(model.Project{Path: proj, Name: "api", TotalSize: 999}); err != nil {
		t.Fatal(err)
	}
	for _, sc := range st.CachedScans() {
		if len(sc.Projects) != 1 || sc.Projects[0].TotalSize != 999 {
			t.Errorf("scan %q was not updated: %+v", sc.Path, sc.Projects)
		}
	}
}

func TestStoreKeepsOpenAtLogin(t *testing.T) {
	dir := t.TempDir()
	st, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if st.OpenAtLogin() || st.Settings().OpenAtLogin {
		t.Fatal("openAtLogin should default to false")
	}
	if err := st.SetOpenAtLogin(true); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewStoreAt(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !reloaded.OpenAtLogin() || !reloaded.Settings().OpenAtLogin {
		t.Fatal("openAtLogin should persist across reloads")
	}
	if err := reloaded.SetOpenAtLogin(false); err != nil {
		t.Fatal(err)
	}
	if reloaded.OpenAtLogin() || reloaded.Settings().OpenAtLogin {
		t.Fatal("openAtLogin should be false after disabling")
	}
}
