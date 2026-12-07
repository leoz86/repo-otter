// Package app is what the frontend calls. It holds the settings, runs the
// scans, and hands the results to the page. The work it does is done by the
// packages around it: the projects are found and measured by the project
// package, the repositories are read by gitx, the space is worked out by
// the space package, and everything is kept by the store package.
package app

import (
	"context"
	"errors"
	"log"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/project"
	"github.com/qiawen/repo-otter/internal/store"
)

// resolveRealRoot resolves symlinks on a root directory once so per-project
// deduplication stays O(1) without extra filesystem syscalls per project.
func resolveRealRoot(rootPath string) string {
	clean := filepath.Clean(rootPath)
	if resolved, err := filepath.EvalSymlinks(clean); err == nil {
		return filepath.Clean(resolved)
	}
	return clean
}

// canonicalProjectKey returns a normalized key for deduplicating projects
// across overlapping, nested, symlinked, or differently-cased roots.
func canonicalProjectKey(rootPath, realRoot, projPath string) string {
	cleanProj := filepath.Clean(projPath)
	if rootPath != "" && realRoot != "" {
		cleanRoot := filepath.Clean(rootPath)
		if rel, err := filepath.Rel(cleanRoot, cleanProj); err == nil &&
			rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			cleanProj = filepath.Join(realRoot, rel)
		}
	}
	if runtime.GOOS == "windows" {
		return strings.ToLower(cleanProj)
	}
	return cleanProj
}

var (
	errEmptyTagName       = errors.New("标签名不能为空")
	errEmptyRulePatterns  = errors.New("规则里至少要有一个关键词")
	errNoRoots            = errors.New("还没有添加要扫描的目录")
	errUnknownLang        = errors.New("不认识这种语言")
	errUnknownTag         = errors.New("没有这个标签")
	errUnknownTheme       = errors.New("不认识这种主题")
	errInvalidExternalURL = errors.New("只有 HTTP(S) 链接可以在系统浏览器中打开")
	errNotTrashableCache  = errors.New("该系统缓存不支持直接移入废纸篓，请使用推荐命令清理")
)

// RepoService is what the frontend calls.
type RepoService struct {
	once    sync.Once
	store   *store.Store
	initErr error

	// mu guards lastProjects.
	mu sync.RWMutex
	// lastProjects are the projects the last scan found, by their path.
	lastProjects map[string]model.Project

	// scanMu guards the fields of the scan that runs.
	scanMu sync.Mutex
	// lastDiff is what the scan that ran last found to be changed.
	lastDiff model.ScanDiff
	// scanCancel stops the scan that runs.
	scanCancel context.CancelFunc
	// scanID tells the scans apart.
	scanID int64
	// reclaimCancel stops the reclaim report that is being made.
	reclaimCancel context.CancelFunc
	// reclaimID tells the reclaim reports apart.
	reclaimID int64

	// trayMu guards the platform login-item and tray callbacks.
	trayMu            sync.RWMutex
	openAtLoginReader func() bool
	openAtLoginWriter func(bool) error
	traySync          func()
}

// setup loads the settings the first time the service is used.
func (s *RepoService) setup() error {
	s.once.Do(func() {
		st, err := store.LoadStore()
		if err != nil {
			s.initErr = err
			return
		}
		s.store = st
	})
	return s.initErr
}

// remember keeps a project the scan found, so that the analysis of a
// folder can use its size instead of measuring it again.
func (s *RepoService) remember(project model.Project) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastProjects == nil {
		s.lastProjects = map[string]model.Project{}
	}
	s.lastProjects[project.Path] = project
}

// projectAt is the project the scan found at path.
func (s *RepoService) projectAt(path string) (model.Project, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	project, ok := s.lastProjects[path]
	return project, ok
}

// projectsUnder returns a snapshot of all remembered projects residing at or
// below rootPath.
func (s *RepoService) projectsUnder(rootPath string) []model.Project {
	s.mu.RLock()
	defer s.mu.RUnlock()
	clean := filepath.Clean(rootPath)
	prefix := clean + string(filepath.Separator)
	var out []model.Project
	for path, p := range s.lastProjects {
		if path == clean || strings.HasPrefix(path, prefix) {
			out = append(out, p)
		}
	}
	return out
}

// Roots returns the directories the scanner looks through.
func (s *RepoService) Roots() []model.Root {
	if err := s.setup(); err != nil {
		return nil
	}
	return s.store.Roots()
}

// AddRoot adds a directory to scan.
func (s *RepoService) AddRoot(path string) (model.Root, error) {
	if err := s.setup(); err != nil {
		return model.Root{}, err
	}
	return s.store.AddRoot(path)
}

// RemoveRoot takes a directory out of the scan. What the scan found under
// it is forgotten with it.
func (s *RepoService) RemoveRoot(path string) error {
	if err := s.setup(); err != nil {
		return err
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	s.forget(abs)
	return s.store.RemoveRoot(abs)
}

// SetRootExcludes sets the excluded subdirectory patterns for one scanned root.
func (s *RepoService) SetRootExcludes(root string, patterns []string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetRootExcludes(root, patterns)
}

// forget drops the projects under a directory from what the scan found.
func (s *RepoService) forget(prefix string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	withSeparator := prefix + string(filepath.Separator)
	for path := range s.lastProjects {
		if path == prefix || strings.HasPrefix(path, withSeparator) {
			delete(s.lastProjects, path)
		}
	}
}

// PickRoot asks the user for a directory to scan, and adds it.
func (s *RepoService) PickRoot(ctx context.Context) (model.Root, error) {
	if err := s.setup(); err != nil {
		return model.Root{}, err
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent:    mygo.CallerWindow(ctx),
		Title:     "选择要扫描的目录",
		Message:   "扫描器会在这个目录中找出项目。",
		Directory: true,
	})
	if err != nil {
		return model.Root{}, err
	}
	if len(paths) == 0 {
		return model.Root{}, nil
	}
	return s.store.AddRoot(paths[0])
}

// Tags returns every label, the built-in ones first.
func (s *RepoService) Tags() []model.Tag {
	if err := s.setup(); err != nil {
		return nil
	}
	return s.store.Tags()
}

// CreateTag adds a label of the user's own.
func (s *RepoService) CreateTag(name string, color string, icon string) (model.Tag, error) {
	if err := s.setup(); err != nil {
		return model.Tag{}, err
	}
	return s.store.CreateTag(name, color, icon)
}

// UpdateTag changes the color and the icon of a label.
func (s *RepoService) UpdateTag(name string, color string, icon string) (model.Tag, error) {
	if err := s.setup(); err != nil {
		return model.Tag{}, err
	}
	return s.store.UpdateTag(name, color, icon)
}

// DeleteTag takes a label away, and clears it from the projects that have it.
func (s *RepoService) DeleteTag(name string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.DeleteTag(name)
}

// SetProjectTags puts the labels on the project at path: the ones the user
// set by hand, and the ones the user turned off.
func (s *RepoService) SetProjectTags(path string, tags []string, off []string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetProjectTags(path, tags, off)
}

// Reveal shows a project in the file manager of the desktop.
func (s *RepoService) Reveal(path string) error {
	mygo.Shell.ShowItemInFolder(path)
	return nil
}

// OpenExternal opens a web address in the system browser.
func (s *RepoService) OpenExternal(url string) error {
	url = strings.TrimSpace(url)
	if url == "" {
		return nil
	}
	if !isWebURL(url) {
		return errInvalidExternalURL
	}
	return mygo.Shell.OpenExternal(url)
}

// CachedProjects are the projects of the scans that were kept, so that the
// app can show them without scanning again.
func (s *RepoService) CachedProjects() []model.Project {
	if err := s.setup(); err != nil {
		return nil
	}
	out := make([]model.Project, 0, len(s.store.CachedScans()))
	for _, p := range s.allCachedProjects() {
		s.applyTags(&p)
		p.SanitizeUTF8()
		out = append(out, p)
	}
	s.applyMeta(out)
	return out
}

// allCachedProjects are the projects of the scans that were kept, without
// the labels on them, deduplicated across overlapping or nested roots.
func (s *RepoService) allCachedProjects() []model.Project {
	type entry struct {
		index     int
		scannedAt time.Time
	}
	var out []model.Project
	seen := make(map[string]entry)
	for _, cache := range s.store.CachedScans() {
		realRoot := resolveRealRoot(cache.Path)
		for _, p := range cache.Projects {
			key := canonicalProjectKey(cache.Path, realRoot, p.Path)
			if prev, ok := seen[key]; ok {
				if cache.ScannedAt.After(prev.scannedAt) {
					out[prev.index] = p
					seen[key] = entry{index: prev.index, scannedAt: cache.ScannedAt}
				}
				continue
			}
			seen[key] = entry{index: len(out), scannedAt: cache.ScannedAt}
			out = append(out, p)
		}
	}
	return out
}

// cachedProjects are the projects kept for one directory.
func (s *RepoService) cachedProjects(path string) []model.Project {
	for _, cache := range s.store.CachedScans() {
		if cache.Path == path {
			return cache.Projects
		}
	}
	return nil
}

// FolderAnalysis tells where the space of a directory goes, from what the
// last scan worked out. It measures the directory again when there is
// nothing kept.
func (s *RepoService) FolderAnalysis(path string) (model.FolderAnalysis, error) {
	if err := s.setup(); err != nil {
		return model.FolderAnalysis{}, err
	}
	for _, cache := range s.store.CachedScans() {
		if cache.Path == path && cache.Folder != nil {
			return *cache.Folder, nil
		}
	}
	return s.AnalyzeRoot(path)
}

// ScanSummaries tell what the scans that were kept found, and when they ran.
func (s *RepoService) ScanSummaries() []model.ScanSummary {
	if err := s.setup(); err != nil {
		return nil
	}
	caches := s.store.CachedScans()
	out := make([]model.ScanSummary, 0, len(caches))
	for _, cache := range caches {
		summary := model.ScanSummary{
			Path:      cache.Path,
			ScannedAt: cache.ScannedAt,
			Duration:  cache.Duration,
			Projects:  len(cache.Projects),
		}
		for _, p := range cache.Projects {
			summary.Size += p.TotalSize
		}
		out = append(out, summary)
	}
	return out
}

// LastDiff tells what the scan that ran last found to be changed.
func (s *RepoService) LastDiff() model.ScanDiff {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	return s.lastDiff
}

// setLastDiff keeps what a scan found to be changed.
func (s *RepoService) setLastDiff(diff model.ScanDiff) {
	s.scanMu.Lock()
	defer s.scanMu.Unlock()
	s.lastDiff = diff
}

// Readme reads the README of the project at path, when it is asked for.
func (s *RepoService) Readme(path string) (model.ReadmeInfo, error) {
	name, content, title := project.ReadReadme(path)
	return model.ReadmeInfo{
		Name:    model.CleanUTF8(name),
		Content: model.CleanUTF8(content),
		Title:   model.CleanUTF8(title),
	}, nil
}

// Settings returns the things the user can change.
func (s *RepoService) Settings() model.Settings {
	if err := s.setup(); err != nil {
		return model.Settings{Lang: model.LangZhCN, Theme: model.ThemeSystem, MaxDepth: 4}
	}
	settings := s.store.Settings()
	settings.OpenAtLogin = s.openAtLoginState()
	return settings
}

func (s *RepoService) currentLang() string {
	if err := s.setup(); err != nil {
		return model.LangZhCN
	}
	return s.store.Settings().Lang
}

// openAtLoginState reports the live OS login-item status when the desktop app
// is running, falling back to the stored preference in tests or before Run.
func (s *RepoService) openAtLoginState() bool {
	s.trayMu.RLock()
	reader := s.openAtLoginReader
	s.trayMu.RUnlock()
	if reader != nil {
		return reader()
	}
	if mygo.App.IsReady() {
		return mygo.App.OpenAtLogin()
	}
	if err := s.setup(); err != nil {
		return false
	}
	return s.store.OpenAtLogin()
}

func (s *RepoService) syncTray() {
	s.trayMu.RLock()
	fn := s.traySync
	s.trayMu.RUnlock()
	if fn != nil {
		fn()
	}
}

// SetOpenAtLogin enables or disables starting the app automatically when the
// user logs in.
func (s *RepoService) SetOpenAtLogin(open bool) error {
	if err := s.setup(); err != nil {
		return err
	}
	s.trayMu.RLock()
	writer := s.openAtLoginWriter
	s.trayMu.RUnlock()

	var err error
	if writer != nil {
		err = writer(open)
	} else if mygo.App.IsReady() {
		err = mygo.App.SetOpenAtLogin(open)
	}
	if err != nil {
		actual := s.openAtLoginState()
		_ = s.store.SetOpenAtLogin(actual)
		s.syncTray()
		if mygo.App.IsReady() {
			_ = OpenAtLoginChangedEvent.Broadcast(actual)
		}
		return err
	}
	if err := s.store.SetOpenAtLogin(open); err != nil {
		return err
	}
	s.syncTray()
	if mygo.App.IsReady() {
		_ = OpenAtLoginChangedEvent.Broadcast(open)
	}
	return nil
}

// SetSidebar sets whether the navigation on the left is shown.
func (s *RepoService) SetSidebar(open bool) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetSidebar(open)
}

// SetLanguage sets the language of the interface.
func (s *RepoService) SetLanguage(lang string) error {
	if err := s.setup(); err != nil {
		return err
	}
	if err := s.store.SetLanguage(lang); err != nil {
		return err
	}
	s.syncTray()
	return nil
}

// SetTheme sets how the app is shown.
func (s *RepoService) SetTheme(theme string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetTheme(theme)
}

// Options returns the settings of a scan.
func (s *RepoService) Options() model.ScanOptions {
	if err := s.setup(); err != nil {
		return model.ScanOptions{MaxDepth: 4}
	}
	return model.ScanOptions{MaxDepth: s.store.MaxDepth(), IncludeGoCache: true}
}

// SetMaxDepth changes how deep the scanner looks.
func (s *RepoService) SetMaxDepth(depth int) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetMaxDepth(depth)
}

// trimSpace removes the spaces around a name.
func trimSpace(s string) string {
	return strings.TrimSpace(s)
}

// Run starts the desktop app with this service.
func Run() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	svc := &RepoService{}
	tc := newTrayController(svc)
	svc.traySync = tc.sync
	mygo.Bind(svc)

	// quitting is only accessed on the main thread (OnBeforeQuit, OnQuitCanceled, OnClose).
	quitting := false
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		quitting = true
	})
	mygo.App.OnQuitCanceled(func() {
		quitting = false
	})
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		tc.destroy()
	})
	mygo.App.OnWindowAllClosed(func() {
		if !tc.hasTray() && runtime.GOOS != "darwin" {
			mygo.App.Quit()
		}
	})
	mygo.App.OnActivate(func(hasVisibleWindows bool) {
		if !hasVisibleWindows {
			tc.showWindow()
		}
	})
	mygo.App.OnSecondInstance(func(_ []string, _ string) {
		tc.showWindow()
	})

	mygo.App.WhenReady(func() {
		_ = svc.setup()
		tc.initTray()
		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "RepoOtter",
			Width:           1280,
			Height:          820,
			MinWidth:        1000,
			MinHeight:       560,
			Hidden:          mygo.App.WasOpenedAtLogin() && tc.hasTray(),
			BackgroundColor: "light-dark(#f5f6f8, #0f1114)",
			StateKey:        "main",
			URL:             "/",
		})
		tc.setWindow(win)
		win.OnClose(func(e *mygo.CloseEvent) {
			if !quitting && tc.hasTray() {
				e.PreventDefault()
				win.Hide()
			}
		})
		configureLinkHandling(win)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
