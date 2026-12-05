package gitx

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/format/gitignore"
	"github.com/go-git/go-git/v5/plumbing/format/index"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/qiawen/repo-otter/internal/model"
)

const (
	maxCommitWalk = 5000
	racyWindow    = 2 * time.Second
)

// QuickStamp returns a lightweight fingerprint of the repository's git metadata
// files (HEAD, index, packed-refs, ref directories, root .gitignore). Two scans
// with the same QuickStamp and identical source-tree stats can safely reuse the
// cached ProjectState without reopening the repository.
func QuickStamp(dir string) string {
	gitDir, commonDir, ok := resolveGitDirs(dir)
	if !ok {
		return ""
	}
	var b strings.Builder
	b.Grow(192)
	writeFileStamp(&b, "H", filepath.Join(gitDir, "HEAD"))
	writeFileStamp(&b, "I", filepath.Join(gitDir, "index"))
	writeFileStamp(&b, "P", filepath.Join(commonDir, "packed-refs"))
	writeFileStamp(&b, "L", filepath.Join(gitDir, "logs", "HEAD"))
	writeFileStamp(&b, "RH", filepath.Join(commonDir, "refs", "heads"))
	writeFileStamp(&b, "RR", filepath.Join(commonDir, "refs", "remotes"))
	writeFileStamp(&b, "G", filepath.Join(dir, ".gitignore"))

	// Include the active branch ref file so a commit on the current branch
	// invalidates the stamp even when refs/heads dir mtime does not change.
	if headBytes, err := os.ReadFile(filepath.Join(gitDir, "HEAD")); err == nil {
		line := strings.TrimSpace(string(headBytes))
		b.WriteString("|h=")
		b.WriteString(line)
		if refPath, ok := strings.CutPrefix(line, "ref:"); ok {
			refPath = strings.TrimSpace(refPath)
			writeFileStamp(&b, "R", filepath.Join(commonDir, filepath.FromSlash(refPath)))
		}
	}
	return b.String()
}

func resolveGitDirs(dir string) (gitDir, commonDir string, ok bool) {
	gitPath := filepath.Join(dir, ".git")
	st, err := os.Stat(gitPath)
	if err != nil {
		return "", "", false
	}
	if st.IsDir() {
		return gitPath, gitPath, true
	}
	data, err := os.ReadFile(gitPath)
	if err != nil {
		return "", "", false
	}
	rest, hasPrefix := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
	if !hasPrefix {
		return "", "", false
	}
	gitDir = strings.TrimSpace(rest)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(dir, gitDir)
	}
	gitDir = filepath.Clean(gitDir)
	commonDir = gitDir
	if commonData, err := os.ReadFile(filepath.Join(gitDir, "commondir")); err == nil {
		common := strings.TrimSpace(string(commonData))
		if common != "" {
			if !filepath.IsAbs(common) {
				common = filepath.Join(gitDir, common)
			}
			commonDir = filepath.Clean(common)
		}
	}
	return gitDir, commonDir, true
}

func writeFileStamp(b *strings.Builder, key, path string) {
	info, err := os.Stat(path)
	if err != nil {
		return
	}
	b.WriteByte('|')
	b.WriteString(key)
	b.WriteByte('=')
	b.WriteString(strconv.FormatInt(info.ModTime().UnixNano(), 36))
	b.WriteByte(':')
	b.WriteString(strconv.FormatInt(info.Size(), 36))
}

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

	var headCommit *object.Commit
	head, err := repo.Head()
	if err == nil {
		state.Branch = head.Name().Short()
		if commit, cerr := repo.CommitObject(head.Hash()); cerr == nil {
			headCommit = commit
			state.LastCommit = commit.Author.When
			state.LastCommitMessage = FirstLine(commit.Message)
		}

		// Collect remote tip hashes and identify the tracking branch in a
		// single reference pass.
		trackingName := trackingRefName(repo, state.Branch)
		var trackingHash plumbing.Hash
		var remoteTips []plumbing.Hash
		remoteTipSet := map[plumbing.Hash]bool{}
		if refs, rerr := repo.References(); rerr == nil {
			_ = refs.ForEach(func(ref *plumbing.Reference) error {
				if !ref.Name().IsRemote() {
					return nil
				}
				h := ref.Hash()
				if h.IsZero() {
					return nil
				}
				if !remoteTipSet[h] {
					remoteTipSet[h] = true
					remoteTips = append(remoteTips, h)
				}
				if trackingName != "" && ref.Name() == trackingName {
					trackingHash = h
				}
				return nil
			})
		}

		// Fast path: HEAD matches tracking branch -> 0 unpushed and 0 behind.
		if !state.NoRemote {
			if !trackingHash.IsZero() && head.Hash() == trackingHash {
				state.Unpushed = 0
				state.Behind = 0
			} else {
				if !remoteTipSet[head.Hash()] && len(remoteTips) > 0 {
					state.Unpushed = countUnpushedBFS(repo, head.Hash(), remoteTips)
				} else if len(remoteTips) == 0 {
					state.Unpushed = countCommitsBFS(repo, head.Hash(), maxCommitWalk)
				}
				if !trackingHash.IsZero() && head.Hash() != trackingHash {
					state.Behind = countBehindBFS(repo, head.Hash(), trackingHash)
				}
			}
		}
	}

	// Fast, strictly read-only working tree status check.
	changed, untracked := fastWorktreeStatus(repo, path, headCommit)
	state.Changed = changed
	state.Untracked = untracked
	state.Dirty = changed > 0
	return state
}

// trackingRefName returns the remote reference name that branch tracks.
func trackingRefName(repo *git.Repository, branch string) plumbing.ReferenceName {
	if branch == "" {
		return ""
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
	return plumbing.NewRemoteReferenceName(remote, name)
}

// countCommitsBFS counts commits reachable from start up to limit using a
// visited-pruned BFS.
func countCommitsBFS(repo *git.Repository, start plumbing.Hash, limit int) int {
	visited := make(map[plumbing.Hash]bool, 64)
	queue := []plumbing.Hash{start}
	visited[start] = true
	for len(queue) > 0 && len(visited) < limit {
		h := queue[0]
		queue = queue[1:]
		c, err := repo.CommitObject(h)
		if err != nil {
			continue
		}
		for _, p := range c.ParentHashes {
			if !visited[p] {
				visited[p] = true
				if len(visited) >= limit {
					return limit
				}
				queue = append(queue, p)
			}
		}
	}
	return len(visited)
}

// collectCommitsBFS collects commits reachable from start into into, stopping
// any branch of the graph as soon as it reaches a commit already in into.
func collectCommitsBFS(repo *git.Repository, start plumbing.Hash, into map[plumbing.Hash]bool, limit int) {
	if start.IsZero() || into[start] {
		return
	}
	queue := []plumbing.Hash{start}
	into[start] = true
	added := 1
	for len(queue) > 0 && added < limit {
		h := queue[0]
		queue = queue[1:]
		c, err := repo.CommitObject(h)
		if err != nil {
			continue
		}
		for _, p := range c.ParentHashes {
			if into[p] {
				continue
			}
			into[p] = true
			added++
			if added >= limit {
				return
			}
			queue = append(queue, p)
		}
	}
}

// countUnpushedBFS counts commits reachable from head that are not reachable
// from any remote tip, using visited-pruned BFS so shared ancestors are never
// expanded more than once.
func countUnpushedBFS(repo *git.Repository, head plumbing.Hash, remoteTips []plumbing.Hash) int {
	pushed := make(map[plumbing.Hash]bool, 256)
	for _, tip := range remoteTips {
		collectCommitsBFS(repo, tip, pushed, maxCommitWalk)
	}
	if pushed[head] {
		return 0
	}
	seen := make(map[plumbing.Hash]bool, 32)
	queue := []plumbing.Hash{head}
	seen[head] = true
	count := 0
	for len(queue) > 0 && count < maxCommitWalk {
		h := queue[0]
		queue = queue[1:]
		count++
		c, err := repo.CommitObject(h)
		if err != nil {
			continue
		}
		for _, p := range c.ParentHashes {
			if pushed[p] || seen[p] {
				continue
			}
			seen[p] = true
			queue = append(queue, p)
		}
	}
	return count
}

// countBehindBFS counts commits reachable from remote that are not reachable
// from local head, using visited-pruned BFS.
func countBehindBFS(repo *git.Repository, head, remote plumbing.Hash) int {
	if head == remote {
		return 0
	}
	local := make(map[plumbing.Hash]bool, 256)
	collectCommitsBFS(repo, head, local, maxCommitWalk)
	if local[remote] {
		return 0
	}
	seen := make(map[plumbing.Hash]bool, 32)
	queue := []plumbing.Hash{remote}
	seen[remote] = true
	count := 0
	for len(queue) > 0 && count < maxCommitWalk {
		h := queue[0]
		queue = queue[1:]
		count++
		c, err := repo.CommitObject(h)
		if err != nil {
			continue
		}
		for _, p := range c.ParentHashes {
			if local[p] || seen[p] {
				continue
			}
			seen[p] = true
			queue = append(queue, p)
		}
	}
	return count
}

// fastWorktreeStatus inspects staged, unstaged, and untracked changes strictly
// read-only. It leverages .git/index stat metadata (mtime + size with a
// racy-git guard) to avoid hashing unmodified files and prunes ignored
// directories (such as node_modules and target) during untracked discovery.
func fastWorktreeStatus(repo *git.Repository, root string, headCommit *object.Commit) (changed int, untracked int) {
	idx, err := repo.Storer.Index()
	if err != nil {
		idx = &index.Index{}
	}

	// Read .git/index mtime for the racy-git guard.
	var indexMtime time.Time
	if gitDir, _, ok := resolveGitDirs(root); ok {
		if st, serr := os.Stat(filepath.Join(gitDir, "index")); serr == nil {
			indexMtime = st.ModTime()
		}
	}

	changedSet := make(map[string]struct{}, 16)
	tracked := make(map[string]*index.Entry, len(idx.Entries))
	for _, entry := range idx.Entries {
		p := filepath.ToSlash(entry.Name)
		tracked[p] = entry
	}

	// 1. Staged diff: HEAD tree vs .git/index (pure git object comparison, no disk walk).
	if headCommit != nil {
		if tree, terr := headCommit.Tree(); terr == nil {
			headFiles := make(map[string]struct{}, len(tracked))
			_ = tree.Files().ForEach(func(f *object.File) error {
				p := filepath.ToSlash(f.Name)
				headFiles[p] = struct{}{}
				entry, ok := tracked[p]
				if !ok || entry.Hash != f.Hash {
					changedSet[p] = struct{}{}
				}
				return nil
			})
			for p := range tracked {
				if _, ok := headFiles[p]; !ok {
					changedSet[p] = struct{}{}
				}
			}
		}
	} else {
		// No commits yet: anything staged in the index is a staged addition.
		for p := range tracked {
			changedSet[p] = struct{}{}
		}
	}

	// 2. Unstaged diff: .git/index vs working tree with stat fast path.
	for p, entry := range tracked {
		if _, already := changedSet[p]; already {
			continue
		}
		if entry.SkipWorktree {
			continue
		}
		full := filepath.Join(root, filepath.FromSlash(p))
		fi, lerr := os.Lstat(full)
		if lerr != nil {
			changedSet[p] = struct{}{}
			continue
		}
		// Skip submodule directories tracked as gitlinks.
		if fi.IsDir() {
			continue
		}
		if fi.Mode()&os.ModeSymlink != 0 {
			target, rerr := os.Readlink(full)
			if rerr != nil || hashGitBlobBytes([]byte(target)) != entry.Hash {
				changedSet[p] = struct{}{}
			}
			continue
		}
		if !fi.Mode().IsRegular() {
			continue
		}
		sizeMatches := uint32(fi.Size()) == entry.Size
		mtimeMatches := !entry.ModifiedAt.IsZero() && fi.ModTime().Equal(entry.ModifiedAt)
		racy := !indexMtime.IsZero() && absDuration(fi.ModTime().Sub(indexMtime)) <= racyWindow
		if sizeMatches && mtimeMatches && !racy {
			// Fast path: index stat matches disk cleanly outside racy window.
			continue
		}
		// Verify content via streaming git blob SHA-1.
		if h, herr := hashGitBlobFile(full, fi.Size()); herr != nil || h != entry.Hash {
			changedSet[p] = struct{}{}
		}
	}

	// 3. Untracked files: unsorted walk with incremental .gitignore pruning.
	untracked = countUntrackedFast(root, tracked)
	return len(changedSet) + untracked, untracked
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}

func hashGitBlobBytes(data []byte) plumbing.Hash {
	h := sha1.New()
	_, _ = fmt.Fprintf(h, "blob %d\x00", len(data))
	_, _ = h.Write(data)
	var out plumbing.Hash
	copy(out[:], h.Sum(nil))
	return out
}

func hashGitBlobFile(path string, size int64) (plumbing.Hash, error) {
	f, err := os.Open(path)
	if err != nil {
		return plumbing.ZeroHash, err
	}
	defer func() { _ = f.Close() }()
	h := sha1.New()
	_, _ = fmt.Fprintf(h, "blob %d\x00", size)
	if _, err := io.Copy(h, f); err != nil {
		return plumbing.ZeroHash, err
	}
	var out plumbing.Hash
	copy(out[:], h.Sum(nil))
	return out, nil
}

// countUntrackedFast walks root using unsorted ReadDir, loading .gitignore
// patterns incrementally per directory and skipping ignored subtrees immediately.
func countUntrackedFast(root string, tracked map[string]*index.Entry) int {
	var basePatterns []gitignore.Pattern
	if _, commonDir, ok := resolveGitDirs(root); ok {
		basePatterns = appendIgnoreFile(basePatterns, filepath.Join(commonDir, "info", "exclude"), nil)
	}
	basePatterns = appendIgnoreFile(basePatterns, filepath.Join(root, ".gitignore"), nil)
	baseMatcher := gitignore.NewMatcher(basePatterns)

	untracked := 0
	var walk func(dir string, relParts []string, patterns []gitignore.Pattern, matcher gitignore.Matcher)
	walk = func(dir string, relParts []string, patterns []gitignore.Pattern, matcher gitignore.Matcher) {
		f, err := os.Open(dir)
		if err != nil {
			return
		}
		entries, err := f.ReadDir(-1)
		_ = f.Close()
		if err != nil {
			return
		}

		// Load nested .gitignore if present in this directory.
		if len(relParts) > 0 {
			for _, e := range entries {
				if !e.IsDir() && e.Name() == ".gitignore" {
					domain := append([]string(nil), relParts...)
					nextPatterns := append(make([]gitignore.Pattern, 0, len(patterns)+8), patterns...)
					nextPatterns = appendIgnoreFile(nextPatterns, filepath.Join(dir, ".gitignore"), domain)
					patterns = nextPatterns
					matcher = gitignore.NewMatcher(patterns)
					break
				}
			}
		}

		for _, e := range entries {
			name := e.Name()
			if name == ".git" {
				continue
			}
			childParts := append(relParts[:len(relParts):len(relParts)], name)
			isDir := e.IsDir()
			if matcher.Match(childParts, isDir) {
				continue
			}
			if isDir {
				// Skip nested git repositories (submodules / embedded clones).
				if _, serr := os.Stat(filepath.Join(dir, name, ".git")); serr == nil {
					continue
				}
				walk(filepath.Join(dir, name), childParts, patterns, matcher)
				continue
			}
			relPath := strings.Join(childParts, "/")
			if _, ok := tracked[relPath]; !ok {
				untracked++
			}
		}
	}

	walk(root, nil, basePatterns, baseMatcher)
	return untracked
}

func appendIgnoreFile(patterns []gitignore.Pattern, path string, domain []string) []gitignore.Pattern {
	f, err := os.Open(path)
	if err != nil {
		return patterns
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if strings.TrimSpace(line) == "" || strings.HasPrefix(line, "#") {
			continue
		}
		patterns = append(patterns, gitignore.ParsePattern(line, domain))
	}
	return patterns
}

// hexShort is kept for debug formatting if needed.
var _ = hex.EncodeToString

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
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		return time.Time{}, false
	}
	return commit.Author.When, true
}
