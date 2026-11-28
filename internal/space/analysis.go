// Package space works out where the space of a project goes: the tree of
// its directories, the parts it is divided into, and the languages it is
// written in.
package space

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"

	"github.com/go-enry/go-enry/v2"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
)

// categoryOf tells what kind of space a directory holds.
func categoryOf(name string) string {
	return project.ClassifyDir(name).Class
}

// dirInfo is what one directory holds.
type dirInfo struct {
	size     int64
	children map[string]int64
}

// spaceWalker measures a project and keeps what it found.
type spaceWalker struct {
	opts       model.SpaceOptions
	dirs       map[string]*dirInfo
	langs      map[string]int64
	langColors map[string]string
	categories map[string]int64
	files      int
	dirsCount  int
	truncated  bool
}

// maxSpaceDepth is how deep the walk goes before it counts a directory
// whole instead of looking inside it.
const maxSpaceDepth = 48

// Analyze measures where the space of the project at dir goes.
func Analyze(dir string, opts model.SpaceOptions) model.SpaceAnalysis {
	if opts.MaxDepth <= 0 {
		opts.MaxDepth = 4
	}
	if opts.MaxChildren <= 0 {
		opts.MaxChildren = 40
	}
	analysis := model.SpaceAnalysis{Path: dir}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return analysis
	}

	walker := &spaceWalker{
		opts:       opts,
		dirs:       map[string]*dirInfo{},
		langs:      map[string]int64{},
		langColors: map[string]string{},
		categories: map[string]int64{},
	}
	total := walker.walk(dir, 0)
	analysis.Total = total
	analysis.Files = walker.files
	analysis.Dirs = walker.dirsCount
	analysis.Truncated = walker.truncated
	analysis.Tree = walker.tree(dir, 0)
	analysis.ByCategory = SlicesOfCategories(walker.categories, total)
	analysis.ByLanguage = SlicesOfLanguages(walker.langs, total)
	return analysis
}

// walk measures every directory below path and returns the size of path.
func (w *spaceWalker) walk(path string, depth int) int64 {
	if depth > maxSpaceDepth {
		w.truncated = true
		return project.MeasureDirSize(path)
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		return 0
	}
	info := &dirInfo{children: map[string]int64{}}
	w.dirs[path] = info
	w.dirsCount++

	var total int64
	for _, entry := range entries {
		name := entry.Name()
		full := filepath.Join(path, name)
		if entry.IsDir() {
			category := categoryOf(name)
			if !w.opts.IncludeDeps && (category == model.ClassDeps || category == model.ClassBuild) {
				continue
			}
			size := w.walk(full, depth+1)
			switch category {
			case model.ClassDeps, model.ClassBuild, model.ClassVCS, model.ClassIDE, model.ClassCache:
				w.categories[category] += size
			}
			info.children[name] = size
			total += size
			continue
		}
		fileInfo, err := entry.Info()
		if err != nil {
			continue
		}
		size := fileInfo.Size()
		info.children[name] = size
		total += size
		w.files++
		if lang, ok := project.LanguageOf(name); ok {
			w.langs[lang] += size
			if color := enry.GetColor(lang); color != "" {
				w.langColors[lang] = color
			}
		}
	}
	info.size = total
	return total
}

// tree turns the measured directories into the tree the page shows.
func (w *spaceWalker) tree(path string, depth int) *model.SpaceNode {
	info, ok := w.dirs[path]
	if !ok {
		return nil
	}
	class := project.ClassifyDir(filepath.Base(path))
	node := &model.SpaceNode{
		Name:     filepath.Base(path),
		Path:     path,
		Size:     info.size,
		Kind:     "dir",
		Category: class.Class,
		Tool:     class.Tool,
	}
	if depth >= w.opts.MaxDepth {
		return node
	}

	type child struct {
		name string
		size int64
	}
	children := make([]child, 0, len(info.children))
	for name, size := range info.children {
		children = append(children, child{name, size})
	}
	sort.Slice(children, func(i, j int) bool {
		if children[i].size != children[j].size {
			return children[i].size > children[j].size
		}
		return children[i].name < children[j].name
	})

	keep := len(children)
	if keep > w.opts.MaxChildren {
		keep = w.opts.MaxChildren
	}
	for _, c := range children[:keep] {
		full := filepath.Join(path, c.name)
		if sub, ok := w.dirs[full]; ok {
			if child := w.tree(full, depth+1); child != nil {
				child.Size = sub.size
				node.Children = append(node.Children, child)
				continue
			}
		}
		node.Children = append(node.Children, &model.SpaceNode{
			Name:     c.name,
			Path:     full,
			Size:     c.size,
			Kind:     "file",
			Category: "source",
			Language: languageName(c.name),
		})
	}
	if len(children) > keep {
		var other int64
		for _, c := range children[keep:] {
			other += c.size
		}
		node.Children = append(node.Children, &model.SpaceNode{
			Name:     "其他 " + strconv.Itoa(len(children)-keep) + " 项",
			Path:     path,
			Size:     other,
			Kind:     "other",
			Category: "source",
		})
	}
	return node
}

// languageName is the language of a file, by its name.
func languageName(name string) string {
	lang, _ := project.LanguageOf(name)
	return lang
}

// categoryOrder is the order the categories are shown in.
var categoryOrder = []string{
	model.ClassSource, model.ClassDeps, model.ClassBuild,
	model.ClassVCS, model.ClassIDE, model.ClassCache,
}

// categoryColors are the colors of the categories.
var categoryColors = map[string]string{
	model.ClassSource: "#4f46e5",
	model.ClassDeps:   "#f59e0b",
	model.ClassBuild:  "#64748b",
	model.ClassVCS:    "#8b5cf6",
	model.ClassIDE:    "#06b6d4",
	model.ClassCache:  "#94a3b8",
	"other":           "#94a3b8",
}

// SlicesOfCategories turns the totals into the parts the legend shows.
func SlicesOfCategories(totals map[string]int64, total int64) []model.SpaceSlice {
	out := make([]model.SpaceSlice, 0, len(categoryOrder)+1)
	var sum int64
	for _, name := range categoryOrder {
		size := totals[name]
		if size == 0 {
			continue
		}
		sum += size
		out = append(out, model.SpaceSlice{
			// The name is a key, so that the page can show it in its own
			// language.
			Name:  name,
			Size:  size,
			Color: categoryColors[name],
			Kind:  name,
		})
	}
	if rest := total - sum; rest > 0 {
		out = append(out, model.SpaceSlice{
			Name:  "other",
			Size:  rest,
			Color: categoryColors["other"],
			Kind:  "other",
		})
	}
	return out
}

// SlicesOfLanguages turns the totals of the languages into the parts the
// legend shows.
func SlicesOfLanguages(totals map[string]int64, total int64) []model.SpaceSlice {
	names := make([]string, 0, len(totals))
	var sum int64
	for name, size := range totals {
		if size == 0 {
			continue
		}
		names = append(names, name)
		sum += size
	}
	sort.Slice(names, func(i, j int) bool {
		if totals[names[i]] != totals[names[j]] {
			return totals[names[i]] > totals[names[j]]
		}
		return names[i] < names[j]
	})
	out := make([]model.SpaceSlice, 0, len(names)+1)
	for _, name := range names {
		color := enry.GetColor(name)
		if color == "" {
			color = categoryColors["other"]
		}
		out = append(out, model.SpaceSlice{Name: name, Size: totals[name], Color: color, Kind: "language"})
	}
	if rest := total - sum; rest > 0 {
		out = append(out, model.SpaceSlice{
			Name:  "other",
			Size:  rest,
			Color: categoryColors["other"],
			Kind:  "other",
		})
	}
	return out
}

// MeasurePlainDir measures a directory that holds no project.
func MeasurePlainDir(dir string) (size int64, files int) {
	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		size += info.Size()
		files++
		return nil
	})
	return size, files
}
