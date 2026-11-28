package app

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
)

// The phases a reclaim report goes through.
const (
	phaseFiles  = "files"
	phaseCaches = "caches"
	phaseGit    = "git"
)

// ReclaimProgressEvent is sent while a reclaim report is made.
var ReclaimProgressEvent = mygo.NewEvent[model.ReclaimProgress]("reclaimProgress")

// cacheDir is one of the caches of the machine, with the places it may be
// in. The first one that is there is the one that is shown.
type cacheDir struct {
	key   string
	paths []string
}

// cacheDirs are the caches that grow without a say, and that can be taken
// away without losing anything: they are all downloaded again when they
// are needed.
var cacheDirs = []cacheDir{
	{key: "npm", paths: []string{"~/.npm"}},
	{key: "yarn", paths: []string{"~/.cache/yarn", "~/Library/Caches/Yarn"}},
	{key: "pnpm", paths: []string{"~/.pnpm-store", "~/.local/share/pnpm/store"}},
	{key: "bun", paths: []string{"~/.bun/install/cache"}},
	{key: "pip", paths: []string{"~/.cache/pip", "~/Library/Caches/pip"}},
	{key: "uv", paths: []string{"~/.cache/uv"}},
	{key: "go", paths: []string{"~/go/pkg/mod"}},
	{key: "gradle", paths: []string{"~/.gradle/caches"}},
	{key: "maven", paths: []string{"~/.m2/repository"}},
	{key: "cargo", paths: []string{"~/.cargo/registry"}},
	{key: "nuget", paths: []string{"~/.nuget/packages"}},
	{key: "composer", paths: []string{"~/.composer/cache"}},
	{key: "cocoapods", paths: []string{"~/Library/Caches/CocoaPods"}},
	{key: "xcode", paths: []string{"~/Library/Developer/Xcode/DerivedData"}},
	{key: "homebrew", paths: []string{"~/Library/Caches/Homebrew"}},
}

// Reclaim works out what can be taken back: the projects that are in more
// than one place, the caches of the machine, the projects that have not
// been touched for a long time, and the biggest files of the projects.
func (s *RepoService) Reclaim(ctx context.Context, opts model.ReclaimOptions) (model.ReclaimReport, error) {
	if err := s.setup(); err != nil {
		return model.ReclaimReport{}, err
	}
	if opts.TopFiles <= 0 || opts.TopFiles > 200 {
		opts.TopFiles = 30
	}
	if opts.StaleDays <= 0 {
		opts.StaleDays = 180
	}

	// A report that starts replaces the one before it.
	s.stopReclaim()
	ctx, cancel := context.WithCancel(ctx)
	s.scanMu.Lock()
	s.reclaimCancel = cancel
	s.reclaimID++
	id := s.reclaimID
	s.scanMu.Unlock()
	defer cancel()

	start := time.Now()
	projects := s.projectsByRoot()
	report := model.ReclaimReport{ScannedAt: time.Now()}

	report.Duplicates = findDuplicates(projects)
	for _, group := range report.Duplicates {
		report.Duplicated += group.Reclaim
	}

	// The biggest files of the projects.
	files, canceled := s.findBigFiles(ctx, id, projects, opts.TopFiles, start)
	report.BigFiles = files
	if canceled {
		report.Canceled = true
	}

	// The caches of the machine.
	caches, canceled := s.findCaches(ctx, id, start)
	report.Caches = caches
	for _, cache := range caches {
		report.Cached += cache.Size
	}
	if canceled {
		report.Canceled = true
	}

	// The projects that have not been touched for a long time.
	stale, canceled := s.findStale(ctx, id, projects, opts.StaleDays, start)
	report.Stale = stale
	if canceled {
		report.Canceled = true
	}

	report.Reclaim = report.Duplicated + report.Cached
	return report, nil
}

// CancelReclaim stops the report that is being made.
func (s *RepoService) CancelReclaim() {
	s.stopReclaim()
}

// stopReclaim stops the report that is being made, if there is one.
func (s *RepoService) stopReclaim() {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	if s.reclaimCancel != nil {
		s.reclaimCancel()
		s.reclaimCancel = nil
	}
}

// reportReclaim sends the progress of a report, unless that report has
// been replaced.
func (s *RepoService) reportReclaim(id int64, progress model.ReclaimProgress) {
	s.scanMu.Lock()
	current := s.reclaimID
	s.scanMu.Unlock()
	if id != current {
		return
	}
	progress.ID = id
	ReclaimProgressEvent.Broadcast(progress)
}

// rootProject is a project and the directory it was scanned under.
type rootProject struct {
	root    string
	project model.Project
}

// projectsByRoot are the projects of the scans that were kept, with the
// directory each of them was scanned under.
func (s *RepoService) projectsByRoot() []rootProject {
	var out []rootProject
	for _, cache := range s.store.CachedScans() {
		for _, p := range cache.Projects {
			out = append(out, rootProject{root: cache.Path, project: p})
		}
	}
	return out
}

// findDuplicates works out which projects are in more than one place. The
// ones that share a remote repository are the same project, copied twice.
func findDuplicates(projects []rootProject) []model.DuplicateGroup {
	groups := map[string][]model.DuplicateCopy{}
	names := map[string]string{}
	remotes := map[string]string{}

	for _, item := range projects {
		p := item.project
		key := duplicateKey(p)
		if key == "" {
			continue
		}
		modified := p.LastFile
		if modified.IsZero() {
			modified = p.Modified
		}
		groups[key] = append(groups[key], model.DuplicateCopy{
			Path:     p.Path,
			Size:     p.TotalSize,
			Root:     item.root,
			Modified: modified,
		})
		if _, ok := names[key]; !ok {
			names[key] = p.Name
			remotes[key] = p.RemoteWeb
			if remotes[key] == "" {
				remotes[key] = p.Remote
			}
		}
	}

	out := make([]model.DuplicateGroup, 0, len(groups))
	for key, copies := range groups {
		if len(copies) < 2 {
			continue
		}
		// The copy that was touched last is the one worth keeping.
		sort.SliceStable(copies, func(i, j int) bool {
			return copies[i].Modified.After(copies[j].Modified)
		})
		group := model.DuplicateGroup{
			Name:   names[key],
			Remote: remotes[key],
			Keep:   copies[0].Path,
			Copies: copies,
		}
		for _, copy := range copies[1:] {
			group.Reclaim += copy.Size
		}
		out = append(out, group)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Reclaim != out[j].Reclaim {
			return out[i].Reclaim > out[j].Reclaim
		}
		return out[i].Name < out[j].Name
	})
	return out
}

// duplicateKey is what tells two copies of the same project apart from two
// different projects that happen to have the same name.
func duplicateKey(p model.Project) string {
	if p.Remote == "" {
		return ""
	}
	host, owner, repo := gitx.SplitRemote(p.Remote)
	if host == "" || repo == "" {
		return ""
	}
	return strings.ToLower(host + "/" + owner + "/" + repo)
}

// findBigFiles looks through the projects for the biggest files in them.
func (s *RepoService) findBigFiles(ctx context.Context, id int64, projects []rootProject,
	limit int, start time.Time) ([]model.BigFile, bool) {

	if len(projects) == 0 {
		return nil, false
	}
	var mu sync.Mutex
	var all []model.BigFile
	done := 0
	canceled := false

	workers := workerCount()
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for _, item := range projects {
		if ctx.Err() != nil {
			canceled = true
			break
		}
		wg.Add(1)
		go func(entry rootProject) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			project := entry.project
			files := topFilesIn(project.Path, 5)
			for i := range files {
				files[i].Root = entry.root
			}
			mu.Lock()
			all = append(all, files...)
			done++
			mu.Unlock()
			s.reportReclaim(id, model.ReclaimProgress{
				Phase:   phaseFiles,
				Done:    done,
				Total:   len(projects),
				Current: project.Name,
				Elapsed: time.Since(start).Milliseconds(),
			})
		}(item)
	}
	wg.Wait()

	if ctx.Err() != nil {
		canceled = true
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].Size != all[j].Size {
			return all[i].Size > all[j].Size
		}
		return all[i].Path < all[j].Path
	})
	if len(all) > limit {
		all = all[:limit]
	}
	return all, canceled
}

// topFilesIn looks through the project at dir for the biggest files in it.
func topFilesIn(dir string, limit int) []model.BigFile {
	var out []model.BigFile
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
		size := info.Size()
		if len(out) >= limit && size <= out[len(out)-1].Size {
			return nil
		}
		file := model.BigFile{
			Path: path,
			Name: d.Name(),
			Size: size,
		}
		out = append(out, file)
		sort.Slice(out, func(i, j int) bool {
			if out[i].Size != out[j].Size {
				return out[i].Size > out[j].Size
			}
			return out[i].Path < out[j].Path
		})
		if len(out) > limit {
			out = out[:limit]
		}
		return nil
	})
	return out
}

// findCaches measures the caches of the machine.
func (s *RepoService) findCaches(ctx context.Context, id int64, start time.Time) ([]model.CacheEntry, bool) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, false
	}
	type target struct {
		key   string
		paths []string
	}
	targets := make([]target, 0, len(cacheDirs))
	for _, cache := range cacheDirs {
		paths := cache.paths
		if cache.key == "go" {
			root := project.ModuleCacheRoot()
			if root == "" {
				continue
			}
			paths = []string{root}
		}
		expanded := make([]string, 0, len(paths))
		for _, path := range paths {
			expanded = append(expanded, expandHome(path, home))
		}
		targets = append(targets, target{key: cache.key, paths: expanded})
	}

	var mu sync.Mutex
	out := make([]model.CacheEntry, len(targets))
	done := 0
	canceled := false

	workers := workerCount()
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for i, item := range targets {
		wg.Add(1)
		go func(index int, item target) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			entry := model.CacheEntry{Key: item.key}
			for _, path := range item.paths {
				info, err := os.Stat(path)
				if err != nil || !info.IsDir() {
					continue
				}
				entry.Exists = true
				if entry.Path == "" {
					entry.Path = path
				}
				size, files := project.MeasurePlainDir(path)
				entry.Size += size
				entry.Files += files
			}
			mu.Lock()
			out[index] = entry
			done++
			mu.Unlock()
			s.reportReclaim(id, model.ReclaimProgress{
				Phase:   phaseCaches,
				Done:    done,
				Total:   len(targets),
				Current: item.key,
				Elapsed: time.Since(start).Milliseconds(),
			})
		}(i, item)
	}
	wg.Wait()

	if ctx.Err() != nil {
		canceled = true
	}
	kept := make([]model.CacheEntry, 0, len(out))
	for _, entry := range out {
		if entry.Exists && entry.Size > 0 {
			kept = append(kept, entry)
		}
	}
	sort.Slice(kept, func(i, j int) bool {
		if kept[i].Size != kept[j].Size {
			return kept[i].Size > kept[j].Size
		}
		return kept[i].Key < kept[j].Key
	})
	return kept, canceled
}

// expandHome takes the ~ at the front of a path away.
func expandHome(path, home string) string {
	if path == "~" {
		return home
	}
	if strings.HasPrefix(path, "~/") {
		return filepath.Join(home, path[2:])
	}
	return path
}

// findStale works out which projects have not been touched for a long time.
func (s *RepoService) findStale(ctx context.Context, id int64, projects []rootProject,
	staleDays int, start time.Time) ([]model.StaleProject, bool) {

	if len(projects) == 0 {
		return nil, false
	}
	var mu sync.Mutex
	var out []model.StaleProject
	done := 0
	canceled := false

	workers := workerCount()
	slots := make(chan struct{}, workers)
	var wg sync.WaitGroup

	for _, item := range projects {
		wg.Add(1)
		go func(entry rootProject) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			if ctx.Err() != nil {
				return
			}
			project := entry.project
			last, ok := gitx.LastCommitDate(project.Path)
			if !ok {
				// A project that is not a git repository has no commits.
				// The newest file of it says how alive it is.
				last = project.LastFile
				if last.IsZero() {
					last = project.Modified
				}
			}
			mu.Lock()
			done++
			mu.Unlock()
			s.reportReclaim(id, model.ReclaimProgress{
				Phase:   phaseGit,
				Done:    done,
				Total:   len(projects),
				Current: project.Name,
				Elapsed: time.Since(start).Milliseconds(),
			})
			if last.IsZero() {
				return
			}
			days := int(time.Since(last).Hours() / 24)
			if days < staleDays {
				return
			}
			mu.Lock()
			out = append(out, model.StaleProject{
				Path:       project.Path,
				Name:       project.Name,
				Size:       project.TotalSize,
				Root:       entry.root,
				Remote:     project.Remote,
				LastCommit: last,
				Days:       days,
				Local:      project.Remote == "",
			})
			mu.Unlock()
		}(item)
	}
	wg.Wait()

	if ctx.Err() != nil {
		canceled = true
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].Name < out[j].Name
	})
	return out, canceled
}
