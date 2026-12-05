// Package gitx reads the git repositories of the projects: where they came
// from, what their history says, and what is still unfinished in them. It
// only reads; nothing is ever written to a repository.
package gitx

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Info is what the scanner reads from the git directory of a project.
type Info struct {
	HasGit       bool
	Remote       string
	RemoteWeb    string
	Host         string
	Owner        string
	Repo         string
	Branch       string
	IsWorktree   bool
	WorktreeMain string
	Email        string
}

// ReadInfo reads the git configuration and the current branch of the
// project at dir.
func ReadInfo(dir string) Info {
	gitPath := filepath.Join(dir, ".git")
	info := Info{}

	st, err := os.Stat(gitPath)
	if err != nil {
		return info
	}
	configDir := gitPath
	if !st.IsDir() {
		// A worktree or a submodule keeps a file that points at the real
		// git directory.
		data, err := os.ReadFile(gitPath)
		if err != nil {
			return info
		}
		rest, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
		if !ok {
			return info
		}
		gitPath = strings.TrimSpace(rest)
		if !filepath.IsAbs(gitPath) {
			gitPath = filepath.Join(dir, gitPath)
		}
		gitPath = filepath.Clean(gitPath)
		configDir = gitPath

		// Linked git worktrees store a "commondir" file pointing back to the
		// main repository's .git directory, where config and remotes live.
		if commonData, err := os.ReadFile(filepath.Join(gitPath, "commondir")); err == nil {
			common := strings.TrimSpace(string(commonData))
			if common != "" {
				if !filepath.IsAbs(common) {
					common = filepath.Join(gitPath, common)
				}
				common = filepath.Clean(common)
				configDir = common
				info.IsWorktree = true
				if filepath.Base(common) == ".git" {
					info.WorktreeMain = filepath.Dir(common)
				} else {
					info.WorktreeMain = common
				}
			}
		}
	}

	if f, err := os.Open(filepath.Join(configDir, "config")); err == nil {
		info.Remote, info.Host, info.Owner, info.Repo, info.Email = parseGitConfig(f)
		_ = f.Close()
	}
	// If worktree has its own local config override (extensions.worktreeConfig),
	// check for user.email there too.
	if configDir != gitPath {
		if f, err := os.Open(filepath.Join(gitPath, "config.worktree")); err == nil {
			_, _, _, _, wtEmail := parseGitConfig(f)
			_ = f.Close()
			if wtEmail != "" {
				info.Email = wtEmail
			}
		}
	}
	info.RemoteWeb = RemoteWeb(info.Remote)
	info.Branch = readGitBranch(filepath.Join(gitPath, "HEAD"))
	info.HasGit = info.Remote != "" || info.Branch != ""
	return info
}

// parseGitConfig reads the URL of the origin remote and local user.email from
// a git config.
func parseGitConfig(r io.Reader) (remote, host, owner, repo, email string) {
	sc := bufio.NewScanner(r)
	section := ""
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, ";") {
			continue
		}
		if strings.HasPrefix(line, "[") {
			section = strings.Trim(line, "[]")
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		k := strings.TrimSpace(key)
		v := strings.TrimSpace(value)
		if section == `remote "origin"` && strings.EqualFold(k, "url") && remote == "" {
			remote = v
		}
		if section == "user" && strings.EqualFold(k, "email") && email == "" {
			email = v
		}
	}
	host, owner, repo = SplitRemote(remote)
	return
}

// SplitRemote takes the host, the owner and the repository name out of a
// remote URL, which may be https, ssh or the scp-like form.
func SplitRemote(remote string) (host, owner, repo string) {
	if remote == "" {
		return "", "", ""
	}
	rest := remote
	if i := strings.Index(rest, "://"); i >= 0 {
		rest = rest[i+3:]
	}
	if i := strings.Index(rest, "@"); i >= 0 {
		rest = rest[i+1:]
	}
	if i := strings.Index(rest, "/"); i >= 0 {
		// scp-like form: git@github.com:owner/repo.git
		if j := strings.Index(rest[:i], ":"); j >= 0 {
			host = rest[:j]
			rest = rest[j+1:]
			i = strings.Index(rest, "/")
		} else {
			host = rest[:i]
			rest = rest[i+1:]
		}
	}
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	parts = parts[:len(parts):len(parts)]
	if len(parts) == 0 {
		return host, "", ""
	}
	repo = strings.TrimSuffix(parts[len(parts)-1], ".git")
	if len(parts) >= 2 {
		owner = parts[len(parts)-2]
	}
	return host, owner, repo
}

// RemoteWeb is the address of the repository in a browser. A remote that
// points at a folder on this machine has none.
func RemoteWeb(remote string) string {
	host, owner, repo := SplitRemote(remote)
	if host == "" || repo == "" {
		return ""
	}
	if owner == "" {
		return "https://" + host + "/" + repo
	}
	return "https://" + host + "/" + owner + "/" + repo
}

// readGitBranch reads the branch the project is on.
func readGitBranch(head string) string {
	data, err := os.ReadFile(head)
	if err != nil {
		return ""
	}
	line := strings.TrimSpace(string(data))
	if rest, ok := strings.CutPrefix(line, "ref: refs/heads/"); ok {
		return rest
	}
	// A detached HEAD names the commit it is at.
	if len(line) >= 7 {
		return line[:7]
	}
	return ""
}
