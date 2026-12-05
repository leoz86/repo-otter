package app

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
	"github.com/qiawen/repo-otter/internal/space"
)

// Analyze tells where the space of the project at path goes.
func (s *RepoService) Analyze(path string, opts model.SpaceOptions) (model.SpaceAnalysis, error) {
	if err := s.setup(); err != nil {
		return model.SpaceAnalysis{}, err
	}
	return space.Analyze(path, opts), nil
}

// AnalyzeRoot tells where the space of the folder at path goes, one entry
// for every project and every directory in it. Projects already measured
// (including projects nested inside grouping folders) reuse their cached size
// instead of being walked a second time.
func (s *RepoService) AnalyzeRoot(path string) (model.FolderAnalysis, error) {
	return s.analyzeRootContext(context.Background(), path)
}

func (s *RepoService) analyzeRootContext(ctx context.Context, path string) (model.FolderAnalysis, error) {
	if err := s.setup(); err != nil {
		return model.FolderAnalysis{}, err
	}
	if ctx.Err() != nil {
		return model.FolderAnalysis{}, ctx.Err()
	}

	cleanRoot := filepath.Clean(path)
	entries, err := os.ReadDir(cleanRoot)
	if err != nil {
		return model.FolderAnalysis{}, err
	}

	// Build fast lookup tables for all already-measured projects under root.
	knownProjects := s.projectsUnder(cleanRoot)
	directProject := make(map[string]model.Project, len(knownProjects))
	skipPaths := make(map[string]bool, len(knownProjects))
	nestedByChild := make(map[string][]model.Project)
	rootPrefix := cleanRoot + string(filepath.Separator)

	for _, p := range knownProjects {
		cleanP := filepath.Clean(p.Path)
		directProject[cleanP] = p
		skipPaths[cleanP] = true
		if strings.HasPrefix(cleanP, rootPrefix) {
			rel := cleanP[len(rootPrefix):]
			if idx := strings.IndexRune(rel, filepath.Separator); idx > 0 {
				topChild := filepath.Join(cleanRoot, rel[:idx])
				nestedByChild[topChild] = append(nestedByChild[topChild], p)
			}
		}
	}

	excludes := s.store.RootExcludes(cleanRoot)
	isExcluded := buildExcludeMatcher(cleanRoot, excludes)

	type indexedEntry struct {
		entry model.FolderEntry
		ok    bool
	}
	results := make([]indexedEntry, len(entries))

	// Measure top-level entries concurrently so any remaining non-project
	// folders do not serialize the root summary.
	workers := workerCount()
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for i, entry := range entries {
		name := entry.Name()
		full := filepath.Join(cleanRoot, name)
		if !entry.IsDir() {
			info, ierr := entry.Info()
			if ierr != nil {
				continue
			}
			results[i] = indexedEntry{
				entry: model.FolderEntry{
					Name:  name,
					Path:  full,
					Size:  info.Size(),
					Files: 1,
				},
				ok: true,
			}
			continue
		}

		// Case 1: top-level directory is itself a scanned project -> O(1) reuse.
		if p, ok := directProject[full]; ok {
			results[i] = indexedEntry{
				entry: model.FolderEntry{
					Name:      name,
					Path:      full,
					Size:      p.TotalSize,
					IsProject: true,
					Files:     p.FileCount,
				},
				ok: true,
			}
			continue
		}

		if isExcluded(full, name) {
			continue
		}

		wg.Add(1)
		go func(idx int, dirName, dirPath string) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			var size int64
			var files int
			nested := nestedByChild[dirPath]
			for _, p := range nested {
				size += p.TotalSize
				files += p.FileCount
			}
			// Only walk non-project leftovers inside grouping folders (skipping
			// every already-measured nested project and any excluded paths).
			extraSize, extraFiles := project.MeasurePlainDirSkipping(dirPath, skipPaths, isExcluded)
			results[idx] = indexedEntry{
				entry: model.FolderEntry{
					Name:  dirName,
					Path:  dirPath,
					Size:  size + extraSize,
					Files: files + extraFiles,
				},
				ok: true,
			}
		}(i, name, full)
	}
	wg.Wait()
	if ctx.Err() != nil {
		return model.FolderAnalysis{}, ctx.Err()
	}

	analysis := model.FolderAnalysis{Path: cleanRoot, Name: filepath.Base(cleanRoot)}
	for _, r := range results {
		if r.ok {
			analysis.Entries = append(analysis.Entries, r.entry)
		}
	}
	sort.Slice(analysis.Entries, func(i, j int) bool {
		if analysis.Entries[i].Size != analysis.Entries[j].Size {
			return analysis.Entries[i].Size > analysis.Entries[j].Size
		}
		return analysis.Entries[i].Name < analysis.Entries[j].Name
	})
	for _, entry := range analysis.Entries {
		analysis.Total += entry.Size
	}

	// Aggregate category and language slices from ALL known projects under root
	// (including those inside grouping subdirectories).
	categories := map[string]int64{}
	languages := map[string]int64{}
	for _, p := range knownProjects {
		if p.Path == cleanRoot {
			continue
		}
		categories[model.ClassSource] += p.SourceSize
		categories[model.ClassDeps] += p.DepSize
		categories[model.ClassBuild] += p.BuildSize
		categories[model.ClassVCS] += p.VCSSize
		categories[model.ClassIDE] += p.IDESize
		categories[model.ClassCache] += p.CacheSize
		for _, language := range p.Languages {
			languages[language.Name] += language.Size
		}
	}
	analysis.ByCategory = space.SlicesOfCategories(categories, analysis.Total)
	analysis.ByLanguage = space.SlicesOfLanguages(languages, analysis.Total)
	return analysis, nil
}

func buildExcludeMatcher(cleanRoot string, excludes []string) func(dir, name string) bool {
	normalized := make([]string, 0, len(excludes))
	for _, pat := range excludes {
		pat = strings.Trim(filepath.ToSlash(strings.TrimSpace(pat)), "/")
		if pat != "" {
			normalized = append(normalized, pat)
		}
	}
	if len(normalized) == 0 {
		return func(string, string) bool { return false }
	}
	return func(dir, name string) bool {
		rel, err := filepath.Rel(cleanRoot, dir)
		if err != nil {
			return false
		}
		relSlash := filepath.ToSlash(rel)
		for _, pat := range normalized {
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
}
