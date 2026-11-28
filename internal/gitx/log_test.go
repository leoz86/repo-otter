package gitx

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func TestHistoryTellsLocalFromRemote(t *testing.T) {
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
	// The remote has the first commit only.
	if err := repo.Storer.SetReference(plumbing.NewHashReference(
		plumbing.NewRemoteReferenceName("origin", "main"), first,
	)); err != nil {
		t.Fatal(err)
	}

	// A second branch, with a commit of its own.
	if err := worktree.Checkout(&git.CheckoutOptions{
		Branch: plumbing.NewBranchReferenceName("feature"),
		Create: true,
	}); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.txt"), []byte("three"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Add("c.txt"); err != nil {
		t.Fatal(err)
	}
	if _, err := worktree.Commit("on the branch", &git.CommitOptions{
		Author: &object.Signature{Name: "Ada", Email: "ada@example.com", When: time.Now()},
	}); err != nil {
		t.Fatal(err)
	}

	log, err := History(dir, "", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Commits) != 3 {
		t.Fatalf("got %d commits, want 3", len(log.Commits))
	}
	if log.Commits[0].Message != "on the branch" {
		t.Errorf("newest commit = %q, want on the branch", log.Commits[0].Message)
	}
	if !log.Commits[0].Local {
		t.Error("the commit that is not pushed should be local")
	}
	if !log.Commits[1].Local {
		t.Error("the commit that is not pushed should be local")
	}
	if log.Commits[2].Local {
		t.Error("the commit the remote has should not be local")
	}
	if log.Ahead != 2 {
		t.Errorf("ahead = %d, want 2", log.Ahead)
	}
	if log.Branch != "feature" {
		t.Errorf("branch = %q, want feature", log.Branch)
	}
	if log.Commits[0].Author != "Ada" {
		t.Errorf("author = %q, want Ada", log.Commits[0].Author)
	}

	// The branches are told apart, and the one that is checked out first.
	if len(log.Branches) != 2 {
		t.Fatalf("got %d branches, want 2: %v", len(log.Branches), log.Branches)
	}
	if !log.Branches[0].Current {
		t.Errorf("the first branch should be the one that is checked out: %v", log.Branches)
	}

	// The history of another branch can be asked for.
	other, err := History(dir, "master", 50)
	if err != nil {
		t.Fatal(err)
	}
	if other.Branch != "master" {
		t.Errorf("branch = %q, want master", other.Branch)
	}
	if len(other.Commits) != 2 || other.Commits[0].Message != "second" {
		t.Errorf("the branch history = %v", other.Commits)
	}
	// And of the one that was asked for by name.
	feature, err := History(dir, "feature", 50)
	if err != nil {
		t.Fatal(err)
	}
	if len(feature.Commits) != 3 || feature.Commits[0].Message != "on the branch" {
		t.Errorf("the branch history = %v", feature.Commits)
	}
}
