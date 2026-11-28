package project

import (
	"os"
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

	var found []string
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
		visited++
		report()
		if ok, _ := isProjectDir(dir); ok {
			found = append(found, dir)
			return
		}
		if depth >= maxDepth {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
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
			walk(filepath.Join(dir, name), depth+1)
		}
	}
	walk(root, 0)
	return found, visited
}
