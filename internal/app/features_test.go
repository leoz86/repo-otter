package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/store"
)

func TestFindDuplicatesSkipsWorktrees(t *testing.T) {
	projects := []rootProject{
		{
			root: "/work",
			project: model.Project{
				Path:      "/work/app",
				Name:      "app",
				Remote:    "git@github.com:acme/app.git",
				TotalSize: 500,
				LastFile:  time.Now(),
			},
		},
		{
			root: "/work",
			project: model.Project{
				Path:         "/work/app-wt",
				Name:         "app",
				Remote:       "git@github.com:acme/app.git",
				TotalSize:    200,
				LastFile:     time.Now(),
				IsWorktree:   true,
				WorktreeMain: "/work/app",
			},
		},
	}
	if groups := findDuplicates(projects); len(groups) != 0 {
		t.Fatalf("worktree was falsely flagged as duplicate clone: %+v", groups)
	}
}

func TestTrashCleanableDirsValidatesAndTrashes(t *testing.T) {
	dataDir := t.TempDir()
	rootDir := t.TempDir()
	projDir := filepath.Join(rootDir, "web")
	nmDir := filepath.Join(projDir, "node_modules")
	pkgDir := filepath.Join(projDir, "packages")

	write(t, filepath.Join(projDir, "package.json"), `{"name":"web"}`)
	write(t, filepath.Join(nmDir, "a.js"), strings.Repeat("x", 1024))
	write(t, filepath.Join(pkgDir, "src.ts"), "export const a = 1;")

	st, err := store.NewStoreAt(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.AddRoot(rootDir); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveScan(model.ScanCache{
		Path: rootDir,
		Projects: []model.Project{
			{Path: projDir, Name: "web", TotalSize: 2048},
		},
	}); err != nil {
		t.Fatal(err)
	}

	svc := &RepoService{store: st}
	svc.once.Do(func() {})

	// Mock trashItem so host Trash is untouched during tests.
	origTrash := trashItem
	var trashedPaths []string
	trashItem = func(p string) error {
		trashedPaths = append(trashedPaths, p)
		return os.RemoveAll(p)
	}
	t.Cleanup(func() { trashItem = origTrash })

	res, err := svc.TrashCleanableDirs([]string{nmDir, pkgDir})
	if err != nil {
		t.Fatalf("TrashCleanableDirs: %v", err)
	}
	if len(res.Trashed) != 1 || res.Trashed[0] != nmDir {
		t.Errorf("trashed = %v, want [%s]", res.Trashed, nmDir)
	}
	if len(res.Failed) != 1 || res.Failed[0].Path != pkgDir {
		t.Errorf("failed = %+v, want packages dir rejected", res.Failed)
	}
	if res.Freed < 1024 {
		t.Errorf("freed = %d, want >= 1024", res.Freed)
	}
	if _, err := os.Stat(pkgDir); err != nil {
		t.Errorf("packages source dir should still exist: %v", err)
	}
}

func TestTrashCacheRejectsNonEphemeralCache(t *testing.T) {
	st, err := store.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	svc := &RepoService{store: st}
	svc.once.Do(func() {})

	if _, err := svc.TrashCache("go"); err == nil {
		t.Fatalf("expected go modcache direct trash to be rejected")
	}
	if _, err := svc.TrashCache("npm"); err == nil {
		t.Fatalf("expected npm cache direct trash to be rejected")
	}
}

func TestSplitCommandArgsAndCustomCommand(t *testing.T) {
	got := splitCommandArgs(`"/usr/local/bin/my editor" --new-window "{path}"`)
	want := []string{"/usr/local/bin/my editor", "--new-window", "{path}"}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("arg[%d] = %q, want %q", i, got[i], want[i])
		}
	}

	cmd, err := buildCustomCommand("nvim {path}", "/tmp/my repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(cmd.Args) != 2 || cmd.Args[1] != "/tmp/my repo" {
		t.Errorf("cmd.Args = %v, want [nvim /tmp/my repo]", cmd.Args)
	}
}

func TestBuildInventoryContent(t *testing.T) {
	roots := []model.Root{{Path: "/work", Name: "work"}}
	projects := []model.Project{
		{
			Path:      "/work/api",
			Name:      "api",
			Ecosystem: "Go",
			Stack:     []string{"Gin"},
			TotalSize: 2048,
			Remote:    "git@github.com:acme/api.git",
			RemoteWeb: "https://github.com/acme/api",
			Tags:      []string{"company"},
			Note:      "core service",
		},
		{
			Path:      "/work/scratch",
			Name:      "scratch",
			TotalSize: 512,
		},
		{
			Path:       "/work/api-wt",
			Name:       "api",
			Remote:     "git@github.com:acme/api.git",
			IsWorktree: true,
		},
	}

	md, err := buildInventoryContent("markdown", projects, roots)
	if err != nil || !strings.Contains(md, "| api |") {
		t.Fatalf("markdown export unexpected: err=%v\n%s", err, md)
	}

	csvOut, err := buildInventoryContent("csv", projects, roots)
	if err != nil || !strings.Contains(csvOut, "core service") {
		t.Fatalf("csv export unexpected: err=%v\n%s", err, csvOut)
	}

	sh, err := buildInventoryContent("clone-script", projects, roots)
	if err != nil {
		t.Fatalf("clone-script err: %v", err)
	}
	if !strings.Contains(sh, "LOCAL-ONLY PROJECTS (1)") {
		t.Errorf("expected local-only reminder in clone script:\n%s", sh)
	}
	if !strings.Contains(sh, "git clone 'git@github.com:acme/api.git'") {
		t.Errorf("expected clone line in script:\n%s", sh)
	}
	if strings.Contains(sh, "api-wt") {
		t.Errorf("worktree should be skipped in clone script:\n%s", sh)
	}
}

func TestStoreBackupAndExcludesRoundTrip(t *testing.T) {
	st1, err := store.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st1.CreateTag("work", "#4f46e5", "briefcase"); err != nil {
		t.Fatal(err)
	}
	if err := st1.SetNote("/work/api", "primary api"); err != nil {
		t.Fatal(err)
	}
	if err := st1.SetRootExcludes("/work", []string{"archives", "tmp/old"}); err != nil {
		t.Fatal(err)
	}
	if _, err := st1.SaveCustomOpener(model.CustomOpener{
		Name:    "Neovim",
		Kind:    "editor",
		Command: "nvim {path}",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st1.SetDefaultOpener("terminal", "ghostty"); err != nil {
		t.Fatal(err)
	}

	backup := st1.ExportBackup()

	st2, err := store.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	merged, err := st2.ImportBackup(backup)
	if err != nil {
		t.Fatalf("ImportBackup: %v", err)
	}
	if merged == 0 {
		t.Fatalf("expected merged > 0")
	}
	if got := st2.Note("/work/api"); got != "primary api" {
		t.Errorf("note = %q, want primary api", got)
	}
	if got := st2.DefaultOpener("terminal"); got != "ghostty" {
		t.Errorf("default terminal = %q, want ghostty", got)
	}
	if len(st2.CustomOpeners()) != 1 {
		t.Errorf("custom openers = %v, want 1", st2.CustomOpeners())
	}
	if excl := st2.RootExcludes("/work"); len(excl) != 2 {
		t.Errorf("excludes = %v, want 2", excl)
	}
}
