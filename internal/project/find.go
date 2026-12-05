package project

import (
	"path/filepath"
	"strings"
	"time"
)

// Find looks for the projects under root, up to maxDepth levels below it.
// A directory that holds a project marker is a project, and the scanner
// does not look inside it for more. The callback tells how far the search
// has come.
func Find(root string, maxDepth int, includeHidden bool,
	onStep func(visited, found int)) ([]string, int) {
	return FindWithExcludes(root, maxDepth, includeHidden, nil, onStep)
}

// FindWithExcludes looks for projects under root while skipping any directory
// matching one of the exclude patterns (either a directory name such as
// "archives" or a relative slash path such as "old/backups").
func FindWithExcludes(root string, maxDepth int, includeHidden bool, excludes []string,
	onStep func(visited, found int)) ([]string, int) {

	cleanRoot := filepath.Clean(root)
	normalizedExcludes := make([]string, 0, len(excludes))
	for _, pat := range excludes {
		pat = strings.Trim(filepath.ToSlash(strings.TrimSpace(pat)), "/")
		if pat != "" {
			normalizedExcludes = append(normalizedExcludes, pat)
		}
	}

	isExcluded := func(dir, name string) bool {
		if len(normalizedExcludes) == 0 {
			return false
		}
		rel, err := filepath.Rel(cleanRoot, dir)
		if err != nil {
			return false
		}
		relSlash := filepath.ToSlash(rel)
		for _, pat := range normalizedExcludes {
			if strings.Contains(pat, "/") {
				if relSlash == pat || strings.HasPrefix(relSlash, pat+"/") {
					return true
				}
			} else if strings.EqualFold(name, pat) {
				return true
			}
		}
		return false
	}

	var found []string
	seenFound := make(map[string]bool)
	visitedDirs := make(map[string]bool)
	visited := 0
	lastReport := time.Now()
	report := func() {
		if onStep == nil {
			return
		}
		if time.Since(lastReport) < 120*time.Millisecond {
			return
		}
		lastReport = time.Now()
		onStep(visited, len(found))
	}

	var walk func(dir string, depth int)
	walk = func(dir string, depth int) {
		cleanDir := filepath.Clean(dir)
		if visitedDirs[cleanDir] {
			return
		}
		visitedDirs[cleanDir] = true
		visited++
		report()
		entries, err := readDirUnsorted(cleanDir)
		if err != nil {
			return
		}
		if hasProjectMarker(entries) {
			if !seenFound[cleanDir] {
				seenFound[cleanDir] = true
				found = append(found, cleanDir)
			}
			return
		}
		if depth >= maxDepth {
			return
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			name := e.Name()
			if skipDirs[name] {
				continue
			}
			if !includeHidden && strings.HasPrefix(name, ".") {
				continue
			}
			child := filepath.Join(cleanDir, name)
			if isExcluded(child, name) {
				continue
			}
			walk(child, depth+1)
		}
	}
	walk(cleanRoot, 0)
	return found, visited
}
