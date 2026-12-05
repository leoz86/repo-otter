package gitx

import (
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/qiawen/repo-otter/internal/model"
)

// ComputeState reads the state of the project at path from its git
// directory. A project that is not a git repository has no state.
func ComputeState(path string) model.ProjectState {
	state := model.ProjectState{Path: path}
	repo, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return state
	}
	state.HasGit = true

	if remotes, err := repo.Remotes(); err != nil || len(remotes) == 0 {
		state.NoRemote = true
	}

	head, err := repo.Head()
	if err != nil {
		return state
	}
	state.Branch = head.Name().Short()
	if commit, err := repo.CommitObject(head.Hash()); err == nil {
		state.LastCommit = commit.Author.When
		state.LastCommitMessage = FirstLine(commit.Message)
	}

	// The commits of the branch that are on no remote yet. A commit that
	// is on any remote branch was pushed somewhere, so it does not count.
	if !state.NoRemote {
		state.Unpushed = countUnpushed(repo, head.Hash())
	}

	// The branch on the remote that the branch follows. Only then is it
	// known how far the remote has come that the branch does not have.
	if ref, ok := remoteBranch(repo, state.Branch); ok {
		local := commitSet(repo, head.Hash())
		remote := commitSet(repo, ref.Hash())
		for hash := range remote {
			if !local[hash] {
				state.Behind++
			}
		}
	}

	// The changes in the working tree that are not committed.
	if worktree, err := repo.Worktree(); err == nil {
		if status, err := worktree.Status(); err == nil {
			for _, code := range status {
				if code.Worktree == git.Untracked {
					state.Untracked++
				}
				if code.Worktree != git.Unmodified || code.Staging != git.Unmodified {
					state.Changed++
				}
			}
			state.Dirty = state.Changed > 0
		}
	}
	return state
}

// remoteBranch finds the branch on the remote that the branch follows.
func remoteBranch(repo *git.Repository, branch string) (*plumbing.Reference, bool) {
	if branch == "" {
		return nil, false
	}
	remote := "origin"
	name := branch
	if config, err := repo.Config(); err == nil && config != nil {
		if setting, ok := config.Branches[branch]; ok && setting != nil {
			if setting.Remote != "" {
				remote = setting.Remote
			}
			if setting.Merge != "" {
				name = LastSegment(string(setting.Merge))
			}
		}
	}
	ref, err := repo.Reference(plumbing.NewRemoteReferenceName(remote, name), true)
	if err != nil {
		return nil, false
	}
	return ref, true
}

// countUnpushed tells how many commits of the branch are on no remote yet.
func countUnpushed(repo *git.Repository, head plumbing.Hash) int {
	pushed := map[plumbing.Hash]bool{}
	if refs, err := repo.References(); err == nil {
		_ = refs.ForEach(func(ref *plumbing.Reference) error {
			if !ref.Name().IsRemote() {
				return nil
			}
			collectCommits(repo, ref.Hash(), pushed, 5000)
			return nil
		})
	}
	count := 0
	iter, err := repo.Log(&git.LogOptions{From: head})
	if err != nil {
		return 0
	}
	_ = iter.ForEach(func(commit *object.Commit) error {
		if !pushed[commit.Hash] {
			count++
		}
		if count >= 5000 {
			return storerStop
		}
		return nil
	})
	return count
}

// commitSet are the commits a reference reaches.
func commitSet(repo *git.Repository, from plumbing.Hash) map[plumbing.Hash]bool {
	out := map[plumbing.Hash]bool{}
	iter, err := repo.Log(&git.LogOptions{From: from})
	if err != nil {
		return out
	}
	_ = iter.ForEach(func(commit *object.Commit) error {
		out[commit.Hash] = true
		if len(out) >= 5000 {
			return storerStop
		}
		return nil
	})
	return out
}

// LastCommitDate tells when the last commit of the project at path was
// made.
func LastCommitDate(path string) (time.Time, bool) {
	repo, err := git.PlainOpen(path)
	if err != nil {
		return time.Time{}, false
	}
	head, err := repo.Head()
	if err != nil {
		return time.Time{}, false
	}
	iter, err := repo.Log(&git.LogOptions{From: head.Hash()})
	if err != nil {
		return time.Time{}, false
	}
	defer iter.Close()
	commit, err := iter.Next()
	if err != nil {
		return time.Time{}, false
	}
	return commit.Author.When, true
}
