package project

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// cleanRule defines a regeneratable dependency, build or cache directory that
// is safe to move to the system trash. This whitelist is intentionally kept
// separate from specialDirs (used for visual categorization): ambiguous names
// such as "packages", "build", "out", "bin", "env", "dist", or "vendor" are
// excluded here so source code or committed assets are never targeted.
type cleanRule struct {
	Class     string
	Tool      string
	Manifests []string // If non-empty, at least one must exist in the parent dir or project root.
}

var safeCleanRules = map[string]cleanRule{
	// Dependencies (regeneratable via package manager install).
	"node_modules": {
		Class:     model.ClassDeps,
		Tool:      "node",
		Manifests: []string{"package.json"},
	},
	".venv": {
		Class: model.ClassDeps,
		Tool:  "python",
	},
	"Pods": {
		Class:     model.ClassDeps,
		Tool:      "cocoapods",
		Manifests: []string{"Podfile"},
	},
	".gradle": {
		Class:     model.ClassDeps,
		Tool:      "gradle",
		Manifests: []string{"build.gradle", "build.gradle.kts", "settings.gradle", "settings.gradle.kts", "gradlew"},
	},
	".dart_tool": {
		Class:     model.ClassDeps,
		Tool:      "dart",
		Manifests: []string{"pubspec.yaml"},
	},
	"elm-stuff": {
		Class:     model.ClassDeps,
		Tool:      "elm",
		Manifests: []string{"elm.json"},
	},

	// Build artifacts (unambiguous tool-owned output directories).
	"target": {
		Class:     model.ClassBuild,
		Tool:      "rust",
		Manifests: []string{"Cargo.toml", "pom.xml", "build.sbt"},
	},
	".next":         {Class: model.ClassBuild, Tool: "nextjs"},
	".nuxt":         {Class: model.ClassBuild, Tool: "nuxt"},
	".output":       {Class: model.ClassBuild, Tool: "nitro"},
	".svelte-kit":   {Class: model.ClassBuild, Tool: "svelte"},
	".parcel-cache": {Class: model.ClassBuild, Tool: "parcel"},
	".turbo":        {Class: model.ClassBuild, Tool: "turborepo"},
	".angular":      {Class: model.ClassBuild, Tool: "angular"},
	".astro":        {Class: model.ClassBuild, Tool: "astro"},
	".docusaurus":   {Class: model.ClassBuild, Tool: "docusaurus"},
	".tox":          {Class: model.ClassBuild, Tool: "tox"},
	"DerivedData":   {Class: model.ClassBuild, Tool: "xcode"},

	// Caches (pure regeneratable caches).
	"__pycache__":   {Class: model.ClassCache, Tool: "python"},
	".pytest_cache": {Class: model.ClassCache, Tool: "pytest"},
	".mypy_cache":   {Class: model.ClassCache, Tool: "mypy"},
	".ruff_cache":   {Class: model.ClassCache, Tool: "ruff"},
	".sass-cache":   {Class: model.ClassCache, Tool: "sass"},
	".nx":           {Class: model.ClassCache, Tool: "nx"},
}

var (
	errNotCleanable       = errors.New("该目录不在可安全清理白名单中")
	errOutsideProject     = errors.New("目标路径不在已扫描的项目目录内")
	errSymlinkNotAllowed  = errors.New("不支持清理符号链接目录")
	errContainsTrackedGit = errors.New("该目录包含受 Git 跟踪的文件，已拦截清理")
	errMissingManifest    = errors.New("未找到对应的项目清单文件，已拦截清理")
)

// FindCleanableDirs discovers regeneratable dependency, build and cache
// directories inside projectDir that pass manifest corroboration and git
// tracked-file checks.
func FindCleanableDirs(projectDir string) []model.CleanableDir {
	tracked := gitx.ReadTrackedIndex(projectDir)
	var out []model.CleanableDir

	_ = filepath.WalkDir(projectDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if !d.IsDir() || path == projectDir {
			return nil
		}
		name := d.Name()
		if name == ".git" || name == ".hg" || name == ".svn" {
			return fs.SkipDir
		}
		// Never follow or delete symlinks.
		if d.Type()&os.ModeSymlink != 0 {
			return fs.SkipDir
		}
		rule, ok := safeCleanRules[name]
		if !ok {
			// Skip heavy VCS/package-store dirs we should never walk into,
			// while still walking into monorepo dirs like packages/ or apps/.
			switch name {
			case "vendor", ".cargo", ".pnpm-store", ".yarn", ".npm", ".bundle", ".pub-cache", ".idea", ".vscode":
				return fs.SkipDir
			}
			return nil
		}

		// Manifest corroboration.
		if !hasCorroboratingManifest(projectDir, filepath.Dir(path), rule.Manifests) {
			return fs.SkipDir
		}

		// Git tracked-file safety gate.
		rel, err := filepath.Rel(projectDir, path)
		if err != nil || strings.HasPrefix(rel, "..") {
			return fs.SkipDir
		}
		if tracked.HasTrackedUnder(rel) {
			return fs.SkipDir
		}

		size := MeasureDirSize(path)
		if size <= 0 {
			return fs.SkipDir
		}
		out = append(out, model.CleanableDir{
			Path:        path,
			ProjectPath: projectDir,
			Name:        name,
			Class:       rule.Class,
			Tool:        rule.Tool,
			Size:        size,
		})
		return fs.SkipDir
	})

	sort.Slice(out, func(i, j int) bool {
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].Path < out[j].Path
	})
	return out
}

// ValidateCleanableTarget re-verifies every safety invariant right before a
// directory is moved to the system trash.
func ValidateCleanableTarget(projectDir, targetPath string) error {
	cleanProj := filepath.Clean(projectDir)
	cleanTarget := filepath.Clean(targetPath)
	rel, err := filepath.Rel(cleanProj, cleanTarget)
	if err != nil || rel == "." || rel == "" || strings.HasPrefix(rel, "..") {
		return errOutsideProject
	}

	info, err := os.Lstat(cleanTarget)
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return errSymlinkNotAllowed
	}
	if !info.IsDir() {
		return errNotCleanable
	}

	rule, ok := safeCleanRules[filepath.Base(cleanTarget)]
	if !ok {
		return errNotCleanable
	}
	if !hasCorroboratingManifest(cleanProj, filepath.Dir(cleanTarget), rule.Manifests) {
		return errMissingManifest
	}
	tracked := gitx.ReadTrackedIndex(cleanProj)
	if tracked.HasTrackedUnder(rel) {
		return errContainsTrackedGit
	}
	return nil
}

// hasCorroboratingManifest checks whether at least one expected manifest file
// exists in either parentDir or projectDir.
func hasCorroboratingManifest(projectDir, parentDir string, manifests []string) bool {
	if len(manifests) == 0 {
		return true
	}
	for _, m := range manifests {
		if fileExists(filepath.Join(parentDir, m)) || fileExists(filepath.Join(projectDir, m)) {
			return true
		}
	}
	return false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
