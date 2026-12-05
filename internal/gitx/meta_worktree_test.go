package gitx

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadInfoWorktreeAndEmail(t *testing.T) {
	base := t.TempDir()
	mainRepo := filepath.Join(base, "main-repo")
	wtRepo := filepath.Join(base, "wt-feature")

	mainGit := filepath.Join(mainRepo, ".git")
	wtGit := filepath.Join(mainGit, "worktrees", "wt-feature")
	if err := os.MkdirAll(wtGit, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(wtRepo, 0o755); err != nil {
		t.Fatal(err)
	}

	config := `[remote "origin"]
	url = git@github.com:acme/otter.git
[user]
	email = dev@acme.com
`
	if err := os.WriteFile(filepath.Join(mainGit, "config"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(mainGit, "HEAD"), []byte("ref: refs/heads/main\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtGit, "commondir"), []byte("../..\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtGit, "HEAD"), []byte("ref: refs/heads/feat/clean\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(wtRepo, ".git"), []byte("gitdir: "+wtGit+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	mainInfo := ReadInfo(mainRepo)
	if mainInfo.IsWorktree {
		t.Errorf("mainRepo should not be marked as worktree")
	}
	if mainInfo.Email != "dev@acme.com" {
		t.Errorf("mainInfo.Email = %q, want dev@acme.com", mainInfo.Email)
	}

	wtInfo := ReadInfo(wtRepo)
	if !wtInfo.IsWorktree {
		t.Fatalf("wtRepo should be detected as worktree")
	}
	if filepath.Clean(wtInfo.WorktreeMain) != filepath.Clean(mainRepo) {
		t.Errorf("WorktreeMain = %q, want %q", wtInfo.WorktreeMain, mainRepo)
	}
	if wtInfo.Remote != "git@github.com:acme/otter.git" {
		t.Errorf("wtInfo.Remote = %q, want origin url from commondir", wtInfo.Remote)
	}
	if wtInfo.Branch != "feat/clean" {
		t.Errorf("wtInfo.Branch = %q, want feat/clean", wtInfo.Branch)
	}
	if wtInfo.Email != "dev@acme.com" {
		t.Errorf("wtInfo.Email = %q, want dev@acme.com", wtInfo.Email)
	}
}
