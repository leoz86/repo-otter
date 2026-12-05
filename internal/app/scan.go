package app

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
)

// The phases a scan goes through.
// The phases of a scan, told by a key so that the page can put them in
// its own language.
const (
	phaseSearch  = "search"
	phaseMeasure = "measure"
	phaseSpace   = "space"
	phaseDone    = "done"
)

// progressThrottle bounds how often measure-phase progress events are broadcast
// over IPC so scanning 500+ projects does not flood the WebView.
const progressThrottle = 100 * time.Millisecond

// ScanProgress says how far a scan has come.
type ScanProgress struct {
	// ID tells the scans apart, so that the page ignores the progress of a
	// scan it has already replaced.
	ID int64 `json:"id"`
	// Phase is search, measure, space or done.
	Phase string `json:"phase"`
	// Root is the directory being walked, and RootName its name.
	Root     string `json:"root"`
	RootName string `json:"rootName"`
	// Dirs is how many directories were looked at.
	Dirs int `json:"dirs"`
	// Found is how many projects have been found.
	Found int `json:"found"`
	// Done and Total say how many projects have been measured.
	Done  int `json:"done"`
	Total int `json:"total"`
	// RootFound, RootDone and RootTotal say the same for the directory
	// being walked.
	RootFound int `json:"rootFound"`
	RootDone  int `json:"rootDone"`
	RootTotal int `json:"rootTotal"`
	// Current is the project being measured.
	Current string `json:"current"`
	// Elapsed is how many milliseconds the scan has taken.
	Elapsed int64 `json:"elapsed"`
}

// ScanProgressEvent is sent while a scan runs.
var ScanProgressEvent = mygo.NewEvent[ScanProgress]("scanProgress")

// Scan looks through the roots and streams every project it finds. The scan
// runs on its own goroutine, and tells the page how far it has come.
func (s *RepoService) Scan(ctx context.Context, opts model.ScanOptions, out *mygo.Channel[model.Project]) error {
	if err := s.setup(); err != nil {
		return err
	}
	// A scan that starts replaces the one before it.
	s.stopScan()
	ctx, cancel := context.WithCancel(ctx)
	s.scanMu.Lock()
	s.scanCancel = cancel
	s.scanID++
	id := s.scanID
	s.scanMu.Unlock()
	defer cancel()

	err := s.scanProjects(ctx, opts, id, func(p model.Project) error { return out.Send(p) })
	if err != nil && ctx.Err() != nil {
		// The scan was stopped, which is not a failure.
		return nil
	}
	return err
}

// CancelScan stops the scan that runs.
func (s *RepoService) CancelScan() {
	s.stopScan()
}

// stopScan stops the scan that runs, if there is one.
func (s *RepoService) stopScan() {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	if s.scanCancel != nil {
		s.scanCancel()
		s.scanCancel = nil
	}
}

// report sends the progress of a scan, unless that scan has been replaced.
func (s *RepoService) report(id int64, progress ScanProgress) {
	s.scanMu.Lock()
	current := s.scanID
	s.scanMu.Unlock()
	if id != current {
		return
	}
	progress.ID = id
	ScanProgressEvent.Broadcast(progress)
}

// scanProjects walks the roots one after the other, measures every project
// it finds (reusing unchanged special-directory and git caches when available),
// works out where the space of each directory goes, and streams each project
// to emit as soon as it is ready.
func (s *RepoService) scanProjects(ctx context.Context, opts model.ScanOptions, id int64,
	emit func(model.Project) error) error {

	if opts.MaxDepth <= 0 {
		opts.MaxDepth = s.store.MaxDepth()
	}
	roots := s.store.Roots()
	if opts.Root != "" {
		// Only the directory that is asked for.
		kept := roots[:0]
		for _, root := range roots {
			if root.Path == opts.Root {
				kept = append(kept, root)
			}
		}
		roots = kept
	}
	if len(roots) == 0 {
		return errNoRoots
	}
	start := time.Now()

	var visitedAll, foundAll, doneAll int
	var diff model.ScanDiff
	var goMemo sync.Map
	emitted := make(map[string]bool)

	for _, root := range roots {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		rootPath := root.Path
		rootName := root.Name

		// A directory that is gone is taken out of the settings, for it
		// would make every scan fail.
		if info, err := os.Stat(rootPath); err != nil || !info.IsDir() {
			if err := s.store.RemoveRoot(rootPath); err != nil {
				return err
			}
			continue
		}

		// Load previous scan results for diffing and incremental reuse.
		before := s.cachedProjects(rootPath)
		var prevByPath map[string]model.Project
		if !opts.Force && len(before) > 0 {
			prevByPath = make(map[string]model.Project, len(before))
			for _, bp := range before {
				prevByPath[bp.Path] = bp
			}
		}

		// Find the projects of this directory, and tell the page how far
		// the search has come.
		excludes := s.store.RootExcludes(rootPath)
		dirs, visited := project.FindWithExcludes(rootPath, opts.MaxDepth, opts.IncludeHidden, excludes,
			func(seen, found int) {
				s.report(id, ScanProgress{
					Phase:     phaseSearch,
					Root:      rootPath,
					RootName:  rootName,
					Dirs:      visitedAll + seen,
					Found:     foundAll + found,
					RootFound: found,
					Elapsed:   time.Since(start).Milliseconds(),
				})
			})
		visitedAll += visited
		foundAll += len(dirs)

		// Forget stale entries under this root before recording fresh ones.
		s.forget(rootPath)

		// Deduplicate across overlapping/nested roots so the frontend stream
		// never receives the same project directory twice in one scan.
		realRoot := resolveRealRoot(rootPath)
		emitUnique := func(p model.Project) error {
			key := canonicalProjectKey(rootPath, realRoot, p.Path)
			if emitted[key] {
				return nil
			}
			emitted[key] = true
			return emit(p)
		}

		// Measure them concurrently and stream each project as soon as ready.
		measured, err := s.measureDirs(ctx, id, dirs, rootPath, rootName, opts, prevByPath, &goMemo, start,
			&counters{visited: visitedAll, found: foundAll, done: doneAll}, emitUnique)
		if err != nil {
			return err
		}
		doneAll += len(dirs)

		// Work out where the space of the directory goes, reusing all
		// measured project sizes (including nested grouped projects).
		s.report(id, ScanProgress{
			Phase:     phaseSpace,
			Root:      rootPath,
			RootName:  rootName,
			Dirs:      visitedAll,
			Found:     foundAll,
			Done:      doneAll,
			Total:     foundAll,
			RootFound: len(dirs),
			RootDone:  len(measured),
			RootTotal: len(dirs),
			Elapsed:   time.Since(start).Milliseconds(),
		})
		folder, err := s.analyzeRootContext(ctx, rootPath)
		if err != nil {
			return err
		}

		// Compare with what the last scan found, and keep the result. The
		// first scan of a directory has nothing to compare with.
		if before != nil {
			diff = mergeDiff(diff, diffScan(before, measured))
		}
		// The README is read when it is asked for, so it is left out of
		// what is kept. What the app keeps about the project by itself is
		// left out too, for it is kept in one place.
		kept := make([]model.Project, len(measured))
		copy(kept, measured)
		for i := range kept {
			kept[i].Readme = ""
			kept[i].Note = ""
			kept[i].Pinned = false
			kept[i].LastOpened = ""
		}
		if err := s.store.SaveScan(model.ScanCache{
			Path:      rootPath,
			ScannedAt: time.Now(),
			Duration:  time.Since(start).Milliseconds(),
			Projects:  kept,
			Folder:    &folder,
		}); err != nil {
			return err
		}
	}

	s.setLastDiff(diff)
	s.report(id, ScanProgress{
		Phase:   phaseDone,
		Found:   foundAll,
		Done:    doneAll,
		Total:   foundAll,
		Elapsed: time.Since(start).Milliseconds(),
	})
	return nil
}

// diffScan tells what changed between two scans of the same directory.
func diffScan(before, after []model.Project) model.ScanDiff {
	var diff model.ScanDiff
	oldByPath := make(map[string]model.Project, len(before))
	for _, p := range before {
		oldByPath[p.Path] = p
	}
	newByPath := make(map[string]model.Project, len(after))
	for _, p := range after {
		newByPath[p.Path] = p
	}
	for path, p := range newByPath {
		old, ok := oldByPath[path]
		if !ok {
			diff.Added = append(diff.Added, p.Name)
			continue
		}
		if p.TotalSize == old.TotalSize {
			continue
		}
		change := model.SpaceChange{Path: path, Name: p.Name, Before: old.TotalSize, After: p.TotalSize}
		if p.TotalSize > old.TotalSize {
			diff.Grown = append(diff.Grown, change)
		} else {
			diff.Shrunk = append(diff.Shrunk, change)
		}
	}
	for path, p := range oldByPath {
		if _, ok := newByPath[path]; !ok {
			diff.Removed = append(diff.Removed, p.Name)
		}
	}
	sort.Strings(diff.Added)
	sort.Strings(diff.Removed)
	sort.Slice(diff.Grown, func(i, j int) bool {
		return diff.Grown[i].After-diff.Grown[i].Before > diff.Grown[j].After-diff.Grown[j].Before
	})
	sort.Slice(diff.Shrunk, func(i, j int) bool {
		return diff.Shrunk[i].Before-diff.Shrunk[i].After > diff.Shrunk[j].Before-diff.Shrunk[j].After
	})
	diff.Empty = diff.IsEmpty()
	return diff
}

// mergeDiff puts the changes of several directories together.
func mergeDiff(into, other model.ScanDiff) model.ScanDiff {
	into.Added = append(into.Added, other.Added...)
	into.Removed = append(into.Removed, other.Removed...)
	into.Grown = append(into.Grown, other.Grown...)
	into.Shrunk = append(into.Shrunk, other.Shrunk...)
	return into
}

// counters are the totals of a scan so far.
type counters struct {
	visited int
	found   int
	done    int
}

// canReuseGitState reports whether the cached ProjectState for prev is still
// valid for the freshly measured project p.
func canReuseGitState(p model.Project, prev *model.Project) bool {
	if prev == nil || prev.State == nil {
		return false
	}
	if !p.HasGit || p.GitStamp == "" || p.GitStamp != prev.GitStamp {
		return false
	}
	return p.SourceSize == prev.SourceSize &&
		p.FileCount == prev.FileCount &&
		p.LastFile.Equal(prev.LastFile)
}

func hasDotGit(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, ".git"))
	return err == nil
}

// measureDirs measures the projects of one directory concurrently and streams
// each project to emit immediately upon completion (avoiding head-of-line
// blocking behind giant repositories).
func (s *RepoService) measureDirs(ctx context.Context, id int64, dirs []string,
	rootPath, rootName string, opts model.ScanOptions, prevByPath map[string]model.Project,
	goMemo *sync.Map, start time.Time, totals *counters,
	emit func(model.Project) error) ([]model.Project, error) {

	if len(dirs) == 0 {
		return nil, nil
	}
	workers := workerCount()
	// What the app keeps about the projects by itself.
	metas := s.metaMap()

	results := make(chan model.Project, workers*2)
	jobs := make(chan string, len(dirs))
	for _, dir := range dirs {
		jobs <- dir
	}
	close(jobs)

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for dir := range jobs {
				if ctx.Err() != nil {
					return
				}
				var prev *model.Project
				if prevByPath != nil {
					if cached, ok := prevByPath[dir]; ok {
						c := cached
						prev = &c
					}
				}
				p := project.MeasureWithCache(dir, opts, prev, goMemo)
				// Compute or reuse the git state of the repository.
				if !opts.Force && canReuseGitState(p, prev) {
					stateCopy := *prev.State
					p.State = &stateCopy
				} else if p.HasGit || hasDotGit(dir) {
					if state := gitx.ComputeState(dir); state.HasGit {
						p.State = &state
					}
				}
				s.applyTags(&p)
				applyOneMeta(metas, &p)
				p.SanitizeUTF8()
				s.remember(p)
				select {
				case results <- p:
				case <-ctx.Done():
					return
				}
			}
		}()
	}
	go func() {
		wg.Wait()
		close(results)
	}()

	rootDone := 0
	measured := make([]model.Project, 0, len(dirs))
	var lastReport time.Time

	for p := range results {
		totals.done++
		rootDone++
		now := time.Now()
		if rootDone == 1 || rootDone == len(dirs) || now.Sub(lastReport) >= progressThrottle {
			lastReport = now
			s.report(id, ScanProgress{
				Phase:     phaseMeasure,
				Root:      rootPath,
				RootName:  rootName,
				Dirs:      totals.visited,
				Found:     totals.found,
				Done:      totals.done,
				Total:     totals.found,
				RootFound: len(dirs),
				RootDone:  rootDone,
				RootTotal: len(dirs),
				Current:   p.Name,
				Elapsed:   time.Since(start).Milliseconds(),
			})
		}
		measured = append(measured, p)
		if err := emit(p); err != nil {
			return measured, err
		}
	}
	if ctx.Err() != nil {
		return measured, ctx.Err()
	}
	return measured, nil
}

// RefreshProject re-measures a single project on disk (size, stack,
// dependencies, git state, worktree and health signals) and updates the cached
// scan in place without rescanning the entire root directory.
func (s *RepoService) RefreshProject(path string) (model.Project, error) {
	if err := s.setup(); err != nil {
		return model.Project{}, err
	}
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return model.Project{}, os.ErrNotExist
	}
	opts := model.ScanOptions{
		MaxDepth:       s.store.MaxDepth(),
		IncludeGoCache: true,
		Force:          true,
	}
	p := project.Measure(path, opts)
	if p.HasGit || hasDotGit(path) {
		if state := gitx.ComputeState(path); state.HasGit {
			p.State = &state
		}
	}
	s.applyTags(&p)
	applyOneMeta(s.metaMap(), &p)
	p.SanitizeUTF8()
	s.remember(p)
	_ = s.store.UpdateCachedProject(p)
	return p, nil
}

// workerCount is how many projects are measured at the same time.
// Scanning hundreds of repositories is predominantly filesystem I/O bound, so
// scaling up to 2x CPU cores (capped at 16) saturates NVMe SSDs without
// exhausting file descriptor limits.
func workerCount() int {
	workers := runtime.NumCPU() * 2
	if workers > 16 {
		workers = 16
	}
	if workers < 4 {
		workers = 4
	}
	return workers
}
