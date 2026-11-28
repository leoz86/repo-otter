package gitx

import (
	"sort"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/qiawen/repo-otter/internal/model"
)

// History returns the history of the project at path, of the branch given,
// or of the branch that is checked out. The commits that are only on this
// machine are told apart from the ones the remote has.
func History(path string, branch string, limit int) (model.GitLog, error) {
	log := model.GitLog{}
	repo, err := git.PlainOpenWithOptions(path, &git.PlainOpenOptions{DetectDotGit: true})
	if err != nil {
		return log, err
	}
	if limit <= 0 || limit > 500 {
		limit = 100
	}

	head, err := repo.Head()
	if err != nil {
		return log, err
	}
	log.Branch = head.Name().Short()
	current := head.Hash()

	// The remote and the branch it follows.
	if _, err := repo.Remote("origin"); err == nil {
		log.Remote = "origin"
		log.RemoteBranch = log.Branch
		if cfg, err := repo.Config(); err == nil && cfg != nil {
			if branch, ok := cfg.Branches[log.Branch]; ok && branch != nil {
				if branch.Merge != "" {
					log.RemoteBranch = LastSegment(string(branch.Merge))
				} else if branch.Remote != "" {
					log.RemoteBranch = branch.Remote
				}
			}
		}
	}

	// The commits the remote has. A commit that is in there has been
	// pushed; the others are only here.
	pushed := map[plumbing.Hash]bool{}
	if refs, err := repo.References(); err == nil {
		_ = refs.ForEach(func(ref *plumbing.Reference) error {
			if !ref.Name().IsRemote() {
				return nil
			}
			collectCommits(repo, ref.Hash(), pushed, 500)
			return nil
		})
	}

	// The local branches.
	log.Branches = listBranches(repo, current, pushed)

	// The branch to show: the one that was asked for, or the one that is
	// checked out.
	from := current
	if branch != "" {
		ref, err := repo.Reference(plumbing.NewBranchReferenceName(branch), true)
		if err != nil {
			return log, err
		}
		from = ref.Hash()
		log.Branch = branch
	}

	// The history of the branch.
	iter, err := repo.Log(&git.LogOptions{From: from})
	if err != nil {
		return log, err
	}
	_ = iter.ForEach(func(commit *object.Commit) error {
		if len(log.Commits) >= limit {
			return storerStop
		}
		hash := commit.Hash
		short := hash.String()[:7]
		log.Commits = append(log.Commits, model.Commit{
			Hash:    hash.String(),
			Short:   short,
			Author:  commit.Author.Name,
			Email:   commit.Author.Email,
			Date:    commit.Author.When.UTC().Format(time.RFC3339),
			Message: FirstLine(commit.Message),
			Local:   !pushed[hash],
		})
		return nil
	})

	for _, commit := range log.Commits {
		if commit.Local {
			log.Ahead++
		}
	}
	log.Behind = countRemoteOnly(repo, from, pushed)
	return log, nil
}

// storerStop ends the walk over the commits.
var storerStop = errStop{}

// errStop is the error that ends a walk over the commits.
type errStop struct{}

func (errStop) Error() string { return "stop" }

// collectCommits puts the commits a reference reaches into a set.
func collectCommits(repo *git.Repository, from plumbing.Hash, into map[plumbing.Hash]bool, limit int) {
	iter, err := repo.Log(&git.LogOptions{From: from})
	if err != nil {
		return
	}
	count := 0
	_ = iter.ForEach(func(commit *object.Commit) error {
		into[commit.Hash] = true
		count++
		if count >= limit {
			return errStop{}
		}
		return nil
	})
}

// countRemoteOnly tells how many commits the remote has that are not in the
// branch that is checked out.
func countRemoteOnly(repo *git.Repository, head plumbing.Hash, pushed map[plumbing.Hash]bool) int {
	iter, err := repo.Log(&git.LogOptions{From: head})
	if err != nil {
		return 0
	}
	here := map[plumbing.Hash]bool{}
	_ = iter.ForEach(func(commit *object.Commit) error {
		here[commit.Hash] = true
		return nil
	})
	count := 0
	for hash := range pushed {
		if !here[hash] {
			count++
		}
	}
	return count
}

// FirstLine is the first line of a commit message.
func FirstLine(message string) string {
	for i, r := range message {
		if r == '\n' {
			return message[:i]
		}
	}
	return message
}

// LastSegment is the last part of a ref, such as main of refs/heads/main.
func LastSegment(ref string) string {
	for i := len(ref) - 1; i >= 0; i-- {
		if ref[i] == '/' {
			return ref[i+1:]
		}
	}
	return ref
}

// listBranches are the local branches of a repository, the one that is
// checked out first, and how many commits each has that the remote does
// not.
func listBranches(repo *git.Repository, current plumbing.Hash, pushed map[plumbing.Hash]bool) []model.GitBranch {
	var out []model.GitBranch
	iter, err := repo.Branches()
	if err != nil {
		return out
	}
	_ = iter.ForEach(func(ref *plumbing.Reference) error {
		branch := model.GitBranch{Name: ref.Name().Short()}
		if ref.Hash() == current {
			branch.Current = true
		}
		branch.Short = ref.Hash().String()[:7]
		if commit, err := repo.CommitObject(ref.Hash()); err == nil {
			branch.Message = FirstLine(commit.Message)
			branch.Date = commit.Author.When.UTC().Format(time.RFC3339)
		}
		branch.Ahead = countAhead(repo, ref.Hash(), pushed)
		out = append(out, branch)
		return nil
	})
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// countAhead tells how many commits a branch has that the remote does not.
func countAhead(repo *git.Repository, from plumbing.Hash, pushed map[plumbing.Hash]bool) int {
	iter, err := repo.Log(&git.LogOptions{From: from})
	if err != nil {
		return 0
	}
	count := 0
	_ = iter.ForEach(func(commit *object.Commit) error {
		if !pushed[commit.Hash] {
			count++
		}
		if count >= 999 {
			return errStop{}
		}
		return nil
	})
	return count
}
