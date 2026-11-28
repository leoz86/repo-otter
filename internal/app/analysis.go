package app

import (
	"os"
	"path/filepath"
	"sort"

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
// for every project and every directory in it. The projects keep the size
// the scan measured, so only what is not a project is measured again.
func (s *RepoService) AnalyzeRoot(path string) (model.FolderAnalysis, error) {
	if err := s.setup(); err != nil {
		return model.FolderAnalysis{}, err
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return model.FolderAnalysis{}, err
	}
	analysis := model.FolderAnalysis{Path: path, Name: filepath.Base(path)}
	for _, entry := range entries {
		full := filepath.Join(path, entry.Name())
		if entry.IsDir() {
			if project, ok := s.projectAt(full); ok {
				analysis.Entries = append(analysis.Entries, model.FolderEntry{
					Name:      entry.Name(),
					Path:      full,
					Size:      project.TotalSize,
					IsProject: true,
					Files:     project.FileCount,
				})
				continue
			}
			size, files := project.MeasurePlainDir(full)
			analysis.Entries = append(analysis.Entries, model.FolderEntry{
				Name:  entry.Name(),
				Path:  full,
				Size:  size,
				Files: files,
			})
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		analysis.Entries = append(analysis.Entries, model.FolderEntry{
			Name:  entry.Name(),
			Path:  full,
			Size:  info.Size(),
			Files: 1,
		})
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

	// The parts and the languages come from what the scan found, for the
	// projects in the folder. What is left over is the rest.
	categories := map[string]int64{}
	languages := map[string]int64{}
	for _, entry := range analysis.Entries {
		project, ok := s.projectAt(entry.Path)
		if !ok {
			continue
		}
		categories[model.ClassSource] += project.SourceSize
		categories[model.ClassDeps] += project.DepSize
		categories[model.ClassBuild] += project.BuildSize
		categories[model.ClassVCS] += project.VCSSize
		categories[model.ClassIDE] += project.IDESize
		categories[model.ClassCache] += project.CacheSize
		for _, language := range project.Languages {
			languages[language.Name] += language.Size
		}
	}
	analysis.ByCategory = space.SlicesOfCategories(categories, analysis.Total)
	analysis.ByLanguage = space.SlicesOfLanguages(languages, analysis.Total)
	return analysis, nil
}
