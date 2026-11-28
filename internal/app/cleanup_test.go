package app

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/qiawen/repo-otter/internal/model"
)

func TestFindDuplicatesTellsTheCopiesOfAProject(t *testing.T) {
	old := time.Now().Add(-72 * time.Hour)
	projects := []rootProject{
		{
			root: "/work",
			project: model.Project{
				Path:      "/work/api",
				Name:      "api",
				Remote:    "git@github.com:acme/api.git",
				RemoteWeb: "https://github.com/acme/api",
				TotalSize: 100,
				LastFile:  old,
			},
		},
		{
			root: "/archive",
			project: model.Project{
				Path:      "/archive/api",
				Name:      "api",
				Remote:    "git@github.com:acme/api.git",
				RemoteWeb: "https://github.com/acme/api",
				TotalSize: 40,
				LastFile:  time.Now(),
			},
		},
		{
			root: "/work",
			project: model.Project{
				Path:      "/work/web",
				Name:      "web",
				Remote:    "git@github.com:acme/web.git",
				RemoteWeb: "https://github.com/acme/web",
				TotalSize: 10,
			},
		},
	}
	groups := findDuplicates(projects)
	if len(groups) != 1 {
		t.Fatalf("groups = %v, want one", groups)
	}
	group := groups[0]
	if group.Name != "api" {
		t.Errorf("name = %q, want api", group.Name)
	}
	if len(group.Copies) != 2 {
		t.Fatalf("copies = %v, want two", group.Copies)
	}
	// The copy that was touched last is the one worth keeping.
	if group.Keep != "/archive/api" {
		t.Errorf("keep = %q, want /archive/api", group.Keep)
	}
	if group.Reclaim != 100 {
		t.Errorf("reclaim = %d, want 100", group.Reclaim)
	}
	// Every copy says which directory it was scanned under.
	if group.Copies[0].Root == "" || group.Copies[1].Root == "" {
		t.Errorf("copies = %v, want the directory of each", group.Copies)
	}
}

func TestFindDuplicatesIgnoresProjectsWithoutARemote(t *testing.T) {
	projects := []rootProject{
		{project: model.Project{Path: "/a/api", Name: "api", TotalSize: 10}},
		{project: model.Project{Path: "/b/api", Name: "api", TotalSize: 10}},
	}
	if groups := findDuplicates(projects); len(groups) != 0 {
		t.Errorf("groups = %v, want none", groups)
	}
}

func TestTopFilesInFindsTheBiggestFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "small.txt"), strings.Repeat("x", 10))
	write(t, filepath.Join(dir, "big.bin"), strings.Repeat("x", 5000))
	write(t, filepath.Join(dir, "nested", "middle.bin"), strings.Repeat("x", 1000))

	files := topFilesIn(dir, 2)
	if len(files) != 2 {
		t.Fatalf("files = %v, want two", files)
	}
	if files[0].Name != "big.bin" {
		t.Errorf("the biggest file is %q, want big.bin", files[0].Name)
	}
	if files[0].Size != 5000 {
		t.Errorf("the size of the biggest file is %d, want 5000", files[0].Size)
	}
	if files[1].Name != "middle.bin" {
		t.Errorf("the second biggest file is %q, want middle.bin", files[1].Name)
	}
}

func TestExpandHome(t *testing.T) {
	if got := expandHome("~/.npm", "/Users/me"); got != "/Users/me/.npm" {
		t.Errorf("expandHome = %q, want /Users/me/.npm", got)
	}
	if got := expandHome("/tmp/cache", "/Users/me"); got != "/tmp/cache" {
		t.Errorf("expandHome = %q, want /tmp/cache", got)
	}
}
