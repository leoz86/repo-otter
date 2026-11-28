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
