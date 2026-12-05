package gitx

import (
	"path/filepath"
	"strings"

	"github.com/go-git/go-git/v5"
)

// TrackedIndex holds the relative slash-separated paths tracked in a
// repository's git index. Reading it is strictly read-only and never modifies
// .git/index.
type TrackedIndex struct {
	HasGit bool
	paths  []string
}

// ReadTrackedIndex reads the tracked file paths from a repository's git index.
// When the directory is not a git repository, HasGit is false.
func ReadTrackedIndex(projectDir string) TrackedIndex {
	repo, err := git.PlainOpenWithOptions(projectDir, &git.PlainOpenOptions{DetectDotGit: false})
	if err != nil {
		return TrackedIndex{}
	}
	idx, err := repo.Storer.Index()
	if err != nil {
		// If git exists but the index cannot be read, mark HasGit true with
		// nil paths; callers can handle empty index safely.
		return TrackedIndex{HasGit: true}
	}
	paths := make([]string, 0, len(idx.Entries))
	for _, entry := range idx.Entries {
		paths = append(paths, filepath.ToSlash(entry.Name))
	}
	return TrackedIndex{HasGit: true, paths: paths}
}

// HasTrackedUnder reports whether any tracked file in the git index resides
// inside the given relative directory path.
func (t TrackedIndex) HasTrackedUnder(relDir string) bool {
	if !t.HasGit || len(t.paths) == 0 {
		return false
	}
	prefix := strings.Trim(filepath.ToSlash(relDir), "/")
	if prefix == "" {
		return len(t.paths) > 0
	}
	prefixWithSlash := prefix + "/"
	for _, p := range t.paths {
		if p == prefix || strings.HasPrefix(p, prefixWithSlash) {
			return true
		}
	}
	return false
}
