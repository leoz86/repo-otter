package gitx

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// makeRepo makes a repository with one commit, and gives the remote branch
// the commit.
func makeRepo(t *testing.T) (string, plumbing.Hash) {
	t.Helper()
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
	hash, err := worktree.Commit("first", &git.CommitOptions{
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
	return dir, hash
}

func TestStateTellsDirtyAndUnpushed(t *testing.T) {
	dir, first := makeRepo(t)
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	// The remote has the commit, so nothing is unpushed.
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "master"), first,
	)); err != nil {
		t.Fatal(err)
	}

	state := ComputeState(dir)
	if !state.HasGit {
		t.Error("the project should be told as a git repository")
	}
	if state.Dirty {
		t.Error("the working tree is clean")
	}
	if state.Unpushed != 0 {
		t.Errorf("unpushed = %d, want 0", state.Unpushed)
	}
	if state.NoRemote {
		t.Error("the project has a remote")
	}
	if state.LastCommit.IsZero() {
		t.Error("the time of the last commit should be known")
	}
	if state.LastCommitMessage != "first" {
		t.Errorf("the last commit = %q, want first", state.LastCommitMessage)
	}
	if state.NeedsAttention() {
		t.Error("nothing needs attention")
	}

	// A change that is not committed.
	if err := os.WriteFile(filepath.Join(dir, "a.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	state = ComputeState(dir)
	if !state.Dirty {
		t.Error("the working tree has a change")
	}
	if state.Changed == 0 {
		t.Error("the changed file should be counted")
	}
	if !state.NeedsAttention() {
		t.Error("the uncommitted change needs attention")
	}
}

func TestStateCountsUnpushedCommits(t *testing.T) {
	dir, first := makeRepo(t)
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	// The remote has only the first commit.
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

	state := ComputeState(dir)
	if state.Unpushed != 1 {
		t.Errorf("unpushed = %d, want 1", state.Unpushed)
	}
	if state.Behind != 0 {
		t.Errorf("behind = %d, want 0", state.Behind)
	}
	if !state.NeedsAttention() {
		t.Error("the commit that is not pushed needs attention")
	}
}

func TestStateOfProjectWithoutGit(t *testing.T) {
	dir := t.TempDir()
	state := ComputeState(dir)
	if state.HasGit {
		t.Error("a plain folder is not a git repository")
	}
	if state.NeedsAttention() {
		t.Error("nothing needs attention")
	}
}

func TestStateDetectsStagedUntrackedAndGitignore(t *testing.T) {
	dir, first := makeRepo(t)
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "master"), first,
	)); err != nil {
		t.Fatal(err)
	}

	// Add .gitignore ignoring node_modules/ and *.log, commit it.
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte("node_modules/\n*.log\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add(".gitignore"); err != nil {
		t.Fatal(err)
	}
	second, err := worktree.Commit("add gitignore", &git.CommitOptions{
		Author: &object.Signature{Name: "Ada", Email: "ada@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "master"), second,
	)); err != nil {
		t.Fatal(err)
	}

	// Ignored files must NOT mark the repo dirty.
	if err := os.MkdirAll(filepath.Join(dir, "node_modules", "pkg"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "node_modules", "pkg", "index.js"), []byte("ignored"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "debug.log"), []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}
	clean := ComputeState(dir)
	if clean.Dirty || clean.Untracked != 0 || clean.Changed != 0 {
		t.Fatalf("expected clean repo with only ignored files, got %+v", clean)
	}

	// Add an untracked file and a staged file.
	if err := os.WriteFile(filepath.Join(dir, "untracked.txt"), []byte("new"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "staged.txt"), []byte("staged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("staged.txt"); err != nil {
		t.Fatal(err)
	}
	dirty := ComputeState(dir)
	if !dirty.Dirty || dirty.Untracked != 1 || dirty.Changed != 2 {
		t.Fatalf("expected dirty(changed=2, untracked=1), got %+v", dirty)
	}
}

func TestStateCountsBehindCommits(t *testing.T) {
	dir, first := makeRepo(t)
	repo, err := git.PlainOpen(dir)
	if err != nil {
		t.Fatal(err)
	}
	worktree, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	// Make a second commit, point remote to it, and move HEAD back to first.
	if err := os.WriteFile(filepath.Join(dir, "b.txt"), []byte("two"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("b.txt"); err != nil {
		t.Fatal(err)
	}
	second, err := worktree.Commit("second", &git.CommitOptions{
		Author: &object.Signature{Name: "Ada", Email: "ada@example.com", When: time.Now()},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "master"), second,
	)); err != nil {
		t.Fatal(err)
	}
	if err := worktree.Reset(&git.ResetOptions{Commit: first, Mode: git.HardReset}); err != nil {
		t.Fatal(err)
	}

	state := ComputeState(dir)
	if state.Behind != 1 {
		t.Errorf("behind = %d, want 1", state.Behind)
	}
	if state.Unpushed != 0 {
		t.Errorf("unpushed = %d, want 0", state.Unpushed)
	}
}
