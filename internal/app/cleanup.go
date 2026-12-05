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
	phaseFiles     = "files"
	phaseCaches    = "caches"
	phaseGit       = "git"
	phaseCleanable = "cleanable"
)

// trashItem moves a file or directory to the system trash. Overridden in tests.
var trashItem = mygo.Shell.TrashItem

// ReclaimProgressEvent is sent while a reclaim report is made.
var ReclaimProgressEvent = mygo.NewEvent[model.ReclaimProgress]("reclaimProgress")

// cacheDir is one of the caches of the machine, with the places it may be
// in. The first one that is there is the one that is shown.
type cacheDir struct {
	key          string
	paths        []string
	cleanCommand string
	canTrash     bool
}

// cacheDirs are the caches that grow without a say, and that can be taken
// away without losing anything: they are all downloaded again when they
// are needed.
var cacheDirs = []cacheDir{
	{key: "npm", paths: []string{"~/.npm"}, cleanCommand: "npm cache clean --force"},
	{key: "yarn", paths: []string{"~/.cache/yarn", "~/Library/Caches/Yarn"}, cleanCommand: "yarn cache clean"},
	{key: "pnpm", paths: []string{"~/.pnpm-store", "~/.local/share/pnpm/store"}, cleanCommand: "pnpm store prune"},
	{key: "bun", paths: []string{"~/.bun/install/cache"}, cleanCommand: "bun pm cache rm"},
	{key: "pip", paths: []string{"~/.cache/pip", "~/Library/Caches/pip"}, cleanCommand: "pip cache purge"},
	{key: "uv", paths: []string{"~/.cache/uv"}, cleanCommand: "uv cache clean"},
	{key: "go", paths: []string{"~/go/pkg/mod"}, cleanCommand: "go clean -modcache"},
	{key: "gradle", paths: []string{"~/.gradle/caches"}},
	{key: "maven", paths: []string{"~/.m2/repository"}},
	{key: "cargo", paths: []string{"~/.cargo/registry"}, cleanCommand: "cargo cache -a"},
	{key: "nuget", paths: []string{"~/.nuget/packages"}, cleanCommand: "dotnet nuget locals all --clear"},
	{key: "composer", paths: []string{"~/.composer/cache"}, cleanCommand: "composer clear-cache"},
	{key: "cocoapods", paths: []string{"~/Library/Caches/CocoaPods"}, cleanCommand: "pod cache clean --all"},
	{key: "xcode", paths: []string{"~/Library/Developer/Xcode/DerivedData"}, canTrash: true},
	{key: "homebrew", paths: []string{"~/Library/Caches/Homebrew"}, cleanCommand: "brew cleanup -s"},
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
	stale, staleDaysMap, canceled := s.findStale(ctx, id, projects, opts.StaleDays, start)
	report.Stale = stale
	if canceled {
		report.Canceled = true
	}

	// Regeneratable dependency/build/cache directories inside projects.
	cleanable, canceled := s.findCleanable(ctx, id, projects, staleDaysMap, opts.StaleDays, start)
	report.Cleanable = cleanable
	for _, item := range cleanable {
		report.CleanableSize += item.Size
	}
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
// directory each of them was scanned under, deduplicated across overlapping
// or nested roots so reclaim never treats one directory as a duplicate of itself.
func (s *RepoService) projectsByRoot() []rootProject {
	type entry struct {
		index     int
		scannedAt time.Time
		rootLen   int
	}
	var out []rootProject
	seen := make(map[string]entry)
	for _, cache := range s.store.CachedScans() {
		realRoot := resolveRealRoot(cache.Path)
		rootLen := len(cache.Path)
		for _, p := range cache.Projects {
			key := canonicalProjectKey(cache.Path, realRoot, p.Path)
			if prev, ok := seen[key]; ok {
				if cache.ScannedAt.After(prev.scannedAt) ||
					(cache.ScannedAt.Equal(prev.scannedAt) && rootLen > prev.rootLen) {
					out[prev.index] = rootProject{root: cache.Path, project: p}
					seen[key] = entry{index: prev.index, scannedAt: cache.ScannedAt, rootLen: rootLen}
				}
				continue
			}
			seen[key] = entry{index: len(out), scannedAt: cache.ScannedAt, rootLen: rootLen}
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
		// Linked git worktrees intentionally share the same remote as their
		// main repository and are not duplicate clones.
		if p.IsWorktree {
			continue
		}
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
		key          string
		paths        []string
		cleanCommand string
		canTrash     bool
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
		targets = append(targets, target{
			key:          cache.key,
			paths:        expanded,
			cleanCommand: cache.cleanCommand,
			canTrash:     cache.canTrash,
		})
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
			entry := model.CacheEntry{
				Key:          item.key,
				CleanCommand: item.cleanCommand,
				CanTrash:     item.canTrash,
			}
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
// It also returns a map of project path -> days since last touch so cleanable
// directories can be tagged with project staleness.
func (s *RepoService) findStale(ctx context.Context, id int64, projects []rootProject,
	staleDays int, start time.Time) ([]model.StaleProject, map[string]int, bool) {

	daysByPath := make(map[string]int, len(projects))
	if len(projects) == 0 {
		return nil, daysByPath, false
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
			mu.Lock()
			daysByPath[project.Path] = days
			if days >= staleDays {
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
			}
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
	return out, daysByPath, canceled
}

// findCleanable discovers safe regeneratable dependency/build/cache directories
// across all scanned projects.
func (s *RepoService) findCleanable(ctx context.Context, id int64, projects []rootProject,
	daysByPath map[string]int, staleDays int, start time.Time) ([]model.CleanableDir, bool) {

	if len(projects) == 0 {
		return nil, false
	}
	var mu sync.Mutex
	var all []model.CleanableDir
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
			p := entry.project
			dirs := project.FindCleanableDirs(p.Path)
			days := daysByPath[p.Path]
			for i := range dirs {
				dirs[i].ProjectName = p.Name
				dirs[i].Root = entry.root
				dirs[i].Days = days
				dirs[i].Stale = days >= staleDays
			}
			mu.Lock()
			all = append(all, dirs...)
			done++
			mu.Unlock()
			s.reportReclaim(id, model.ReclaimProgress{
				Phase:   phaseCleanable,
				Done:    done,
				Total:   len(projects),
				Current: p.Name,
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
	return all, canceled
}

// TrashCleanableDirs safely validates and moves the selected dependency, build,
// or cache directories to the system trash. It never deletes permanently and
// re-checks whitelist rules and git tracked files before touching disk.
func (s *RepoService) TrashCleanableDirs(paths []string) (model.TrashResult, error) {
	if err := s.setup(); err != nil {
		return model.TrashResult{}, err
	}
	projects := s.projectsByRoot()
	var result model.TrashResult
	affected := map[string]bool{}

	for _, raw := range model.Dedupe(paths) {
		target := filepath.Clean(raw)
		owner, ok := findOwningProject(target, projects)
		if !ok {
			result.Failed = append(result.Failed, model.TrashItemError{
				Path:   target,
				Reason: "目标路径不在已扫描的项目目录内",
			})
			continue
		}
		if err := project.ValidateCleanableTarget(owner.project.Path, target); err != nil {
			result.Failed = append(result.Failed, model.TrashItemError{
				Path:   target,
				Reason: err.Error(),
			})
			continue
		}
		size := project.MeasureDirSize(target)
		if err := trashItem(target); err != nil {
			result.Failed = append(result.Failed, model.TrashItemError{
				Path:   target,
				Reason: err.Error(),
			})
			continue
		}
		result.Trashed = append(result.Trashed, target)
		result.Freed += size
		affected[owner.project.Path] = true
	}

	// Re-measure affected projects so cached sizes stay accurate.
	for projPath := range affected {
		_, _ = s.RefreshProject(projPath)
	}
	return result, nil
}

// TrashCache moves a whitelisted ephemeral system cache (such as Xcode
// DerivedData) to the system trash. Caches without CanTrash are rejected.
func (s *RepoService) TrashCache(key string) (model.TrashResult, error) {
	if err := s.setup(); err != nil {
		return model.TrashResult{}, err
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return model.TrashResult{}, err
	}
	var spec *cacheDir
	for i := range cacheDirs {
		if cacheDirs[i].key == key {
			spec = &cacheDirs[i]
			break
		}
	}
	if spec == nil || !spec.canTrash {
		return model.TrashResult{}, errNotTrashableCache
	}
	var result model.TrashResult
	for _, p := range spec.paths {
		full := expandHome(p, home)
		info, err := os.Lstat(full)
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			continue
		}
		size := project.MeasureDirSize(full)
		if err := trashItem(full); err != nil {
			result.Failed = append(result.Failed, model.TrashItemError{
				Path:   full,
				Reason: err.Error(),
			})
			continue
		}
		result.Trashed = append(result.Trashed, full)
		result.Freed += size
	}
	return result, nil
}

// findOwningProject locates the most specific scanned project containing target.
func findOwningProject(target string, projects []rootProject) (rootProject, bool) {
	var best rootProject
	found := false
	for _, item := range projects {
		projPath := filepath.Clean(item.project.Path)
		rel, err := filepath.Rel(projPath, target)
		if err != nil || rel == "." || rel == "" || strings.HasPrefix(rel, "..") {
			continue
		}
		if !found || len(projPath) > len(best.project.Path) {
			best = item
			found = true
		}
	}
	return best, found
}
