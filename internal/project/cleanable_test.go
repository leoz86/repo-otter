package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestFindCleanableDirsSafetyWhitelist(t *testing.T) {
	root := t.TempDir()
	// Monorepo with packages/ source dir, node_modules inside packages/web,
	// build scripts in build/, and a real .next dir.
	writeFile(t, filepath.Join(root, "package.json"), `{"name":"mono","dependencies":{"react":"^19.0.0"}}`)
	writeFile(t, filepath.Join(root, "packages", "web", "package.json"), `{"name":"web"}`)
	writeFile(t, filepath.Join(root, "packages", "web", "index.ts"), "export const x = 1;")
	writeFile(t, filepath.Join(root, "packages", "web", "node_modules", "pkg", "index.js"), strings.Repeat("a", 500))
	writeFile(t, filepath.Join(root, "packages", "web", ".next", "cache.bin"), strings.Repeat("b", 400))
	writeFile(t, filepath.Join(root, "build", "release.sh"), "#!/bin/sh\necho hi")
	writeFile(t, filepath.Join(root, "bin", "cli.sh"), "#!/bin/sh\necho cli")
	writeFile(t, filepath.Join(root, "env", "prod.yaml"), "port: 8080")
	// target without Cargo.toml or pom.xml must be ignored.
	writeFile(t, filepath.Join(root, "target", "data.bin"), strings.Repeat("c", 300))

	found := FindCleanableDirs(root)
	got := map[string]bool{}
	for _, item := range found {
		rel, _ := filepath.Rel(root, item.Path)
		got[filepath.ToSlash(rel)] = true
	}

	if !got["packages/web/node_modules"] {
		t.Errorf("expected packages/web/node_modules to be cleanable, got %v", got)
	}
	if !got["packages/web/.next"] {
		t.Errorf("expected packages/web/.next to be cleanable, got %v", got)
	}
	for _, forbidden := range []string{"packages", "build", "bin", "env", "target"} {
		if got[forbidden] {
			t.Errorf("forbidden ambiguous dir %q was returned as cleanable", forbidden)
		}
		if err := ValidateCleanableTarget(root, filepath.Join(root, forbidden)); err == nil {
			t.Errorf("ValidateCleanableTarget(%q) succeeded, want error", forbidden)
		}
	}
}

func TestCleanableBlocksGitTrackedFiles(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatalf("git init: %v", err)
	}
	writeFile(t, filepath.Join(dir, "package.json"), `{"name":"tracked-test"}`)
	writeFile(t, filepath.Join(dir, "node_modules", "committed.js"), "module.exports = 1;")
	writeFile(t, filepath.Join(dir, ".next", "untracked.js"), "console.log(1);")

	wt, err := repo.Worktree()
	if err != nil {
		t.Fatalf("worktree: %v", err)
	}
	if _, err := wt.Add("package.json"); err != nil {
		t.Fatalf("git add package.json: %v", err)
	}
	if _, err := wt.Add("node_modules/committed.js"); err != nil {
		t.Fatalf("git add node_modules/committed.js: %v", err)
	}
	if _, err := wt.Commit("init", &git.CommitOptions{
		Author: &object.Signature{Name: "Test", Email: "test@example.com", When: time.Now()},
	}); err != nil {
		t.Fatalf("git commit: %v", err)
	}

	// node_modules has a tracked file -> MUST be blocked.
	if err := ValidateCleanableTarget(dir, filepath.Join(dir, "node_modules")); err == nil {
		t.Fatalf("expected tracked node_modules to be rejected")
	}
	// .next is untracked -> allowed.
	if err := ValidateCleanableTarget(dir, filepath.Join(dir, ".next")); err != nil {
		t.Fatalf("expected untracked .next to be allowed, got: %v", err)
	}

	found := FindCleanableDirs(dir)
	for _, item := range found {
		if item.Name == "node_modules" {
			t.Errorf("tracked node_modules leaked into FindCleanableDirs")
		}
	}
}

func TestCleanableRejectsSymlinkAndEscape(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	writeFile(t, filepath.Join(root, "package.json"), `{"name":"sym"}`)
	writeFile(t, filepath.Join(outside, "secret.txt"), "secret")
	link := filepath.Join(root, "node_modules")
	if err := os.Symlink(outside, link); err != nil {
		t.Skipf("symlink unsupported: %v", err)
	}

	if err := ValidateCleanableTarget(root, link); err == nil {
		t.Errorf("expected symlink node_modules to be rejected")
	}
	if err := ValidateCleanableTarget(root, outside); err == nil {
		t.Errorf("expected outside path to be rejected")
	}
}

func TestDetectStackExtractsDependencies(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "package.json"), `{"dependencies":{"react":"^19","lodash":"^4"},"devDependencies":{"vitest":"^3"}}`)
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.24\n\nrequire (\n\tgithub.com/gin-gonic/gin v1.10.0\n\tgolang.org/x/text v0.18.0 // indirect\n)\n")

	info := DetectStack(dir)
	has := map[string]bool{}
	for _, d := range info.Dependencies {
		has[d] = true
	}
	for _, want := range []string{"react", "lodash", "vitest", "github.com/gin-gonic/gin"} {
		if !has[want] {
			t.Errorf("missing dependency %q in %v", want, info.Dependencies)
		}
	}
	if has["golang.org/x/text"] {
		t.Errorf("indirect go.mod dependency should not be indexed")
	}
}

func TestFindWithExcludes(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "active", "package.json"), `{}`)
	writeFile(t, filepath.Join(root, "archives", "old-app", "package.json"), `{}`)
	writeFile(t, filepath.Join(root, "team", "backups", "copy-app", "package.json"), `{}`)

	found, _ := FindWithExcludes(root, 4, false, []string{"archives", "team/backups"}, nil)
	if len(found) != 1 || filepath.Base(found[0]) != "active" {
		t.Fatalf("found = %v, want only [active]", found)
	}
}

func TestFindEnvFilesSkipsExamples(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, ".env"), "SECRET=1")
	writeFile(t, filepath.Join(dir, ".env.local"), "SECRET=2")
	writeFile(t, filepath.Join(dir, ".env.example"), "SECRET=")
	writeFile(t, filepath.Join(dir, ".env.sample"), "SECRET=")

	got := findEnvFiles(dir)
	if len(got) != 2 || got[0] != ".env" || got[1] != ".env.local" {
		t.Fatalf("findEnvFiles = %v, want [.env .env.local]", got)
	}
}
