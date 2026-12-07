// Package store keeps what the app knows between runs: the directories it
// looks through, the labels of the projects, the words the user wrote about
// them, and what the last scan found. It is one file in the app's user data
// directory.
package store

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/model"
)

// sameDir reports whether two paths refer to the same directory (handling
// uncleaned paths, symlinks, and case-insensitive filesystems).
func sameDir(a, b string) bool {
	ca, cb := filepath.Clean(a), filepath.Clean(b)
	if ca == cb {
		return true
	}
	if runtime.GOOS == "windows" && strings.EqualFold(ca, cb) {
		return true
	}
	ia, errA := os.Stat(ca)
	ib, errB := os.Stat(cb)
	if errA == nil && errB == nil {
		return os.SameFile(ia, ib)
	}
	return false
}

// projectPathKey returns a normalized deduplication key for a project path.
func projectPathKey(p string) string {
	clean := filepath.Clean(p)
	if runtime.GOOS == "windows" {
		return strings.ToLower(clean)
	}
	return clean
}

// dedupeProjects removes duplicate project entries with the same normalized
// path, keeping the first occurrence.
func dedupeProjects(projects []model.Project) []model.Project {
	if len(projects) <= 1 {
		return projects
	}
	seen := make(map[string]bool, len(projects))
	out := make([]model.Project, 0, len(projects))
	for _, p := range projects {
		key := projectPathKey(p.Path)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, p)
	}
	return out
}

// storeFile is what the app keeps between runs.
type storeFile struct {
	Roots       []string            `json:"roots"`
	Tags        []model.Tag         `json:"tags"`
	ProjectTags map[string][]string `json:"projectTags"`
	// TagOff are the labels the user turned off, for the projects the
	// rules of the user would have labelled.
	TagOff map[string][]string `json:"tagOff"`
	// Rules are the rules that label the projects on their own.
	Rules    []model.TagRule `json:"rules"`
	MaxDepth int             `json:"maxDepth"`
	// Notes are the words the user wrote about the projects.
	Notes map[string]string `json:"notes"`
	// Pinned are the projects the user keeps at the top of the list.
	Pinned map[string]bool `json:"pinned"`
	// Opened is when each project was last opened in an editor.
	Opened map[string]time.Time `json:"opened"`
	// Scans are what the last scan found in each directory, so that the
	// app can show it without scanning again.
	Scans map[string]model.ScanCache `json:"scans"`
	// Lang is the language of the interface.
	Lang string `json:"lang"`
	// Theme is how the app is shown.
	Theme string `json:"theme"`
	// Sidebar tells whether the navigation on the left is shown. It is a
	// pointer, so that a file written before it existed is not the same as
	// one that says the navigation is folded away.
	Sidebar *bool `json:"sidebar,omitempty"`
	// Excludes holds per-root subdirectory exclude patterns.
	Excludes map[string][]string `json:"excludes,omitempty"`
	// CustomOpeners are user-defined commands for opening projects.
	CustomOpeners []model.CustomOpener `json:"customOpeners,omitempty"`
	// DefaultEditor is the preferred editor ID.
	DefaultEditor string `json:"defaultEditor,omitempty"`
	// DefaultTerminal is the preferred terminal ID.
	DefaultTerminal string `json:"defaultTerminal,omitempty"`
	// OpenAtLogin remembers whether the user enabled launching at login.
	OpenAtLogin bool `json:"openAtLogin,omitempty"`
}

// The errors the store answers with.
var (
	errEmptyTagName = errors.New("标签名不能为空")
	errUnknownTag   = errors.New("没有这个标签")
	errUnknownLang  = errors.New("不认识这种语言")
	errUnknownTheme = errors.New("不认识这种主题")
)

// Store keeps the roots, the tags and the labels of the projects.
type Store struct {
	mu    sync.RWMutex
	path  string
	state storeFile
}

// LoadStore reads the settings from the app's user data directory, and
// writes them back there when they change.
func LoadStore() (*Store, error) {
	dir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		return nil, err
	}
	return NewStoreAt(dir)
}

// NewStoreAt reads the settings from a directory, and writes them back
// there when they change.
func NewStoreAt(dir string) (*Store, error) {
	s := &Store{path: filepath.Join(dir, "state.json")}
	s.state = storeFile{
		Tags:        []model.Tag{},
		ProjectTags: map[string][]string{},
		TagOff:      map[string][]string{},
		Notes:       map[string]string{},
		Pinned:      map[string]bool{},
		Opened:      map[string]time.Time{},
		MaxDepth:    4,
		Scans:       map[string]model.ScanCache{},
		Lang:        model.LangZhCN,
		Theme:       model.ThemeSystem,
		Excludes:    map[string][]string{},
	}
	if data, err := os.ReadFile(s.path); err == nil {
		_ = json.Unmarshal(data, &s.state)
	}
	// The labels the app used to ship with are taken away: the labels are
	// the user's own now.
	keptTags := s.state.Tags[:0]
	for _, tag := range s.state.Tags {
		if !tag.Builtin {
			keptTags = append(keptTags, tag)
		}
	}
	s.state.Tags = keptTags
	if s.state.ProjectTags == nil {
		s.state.ProjectTags = map[string][]string{}
	}
	if s.state.TagOff == nil {
		s.state.TagOff = map[string][]string{}
	}
	if s.state.Notes == nil {
		s.state.Notes = map[string]string{}
	}
	if s.state.Pinned == nil {
		s.state.Pinned = map[string]bool{}
	}
	if s.state.Opened == nil {
		s.state.Opened = map[string]time.Time{}
	}
	if s.state.MaxDepth <= 0 {
		s.state.MaxDepth = 4
	}
	if s.state.Scans == nil {
		s.state.Scans = map[string]model.ScanCache{}
	}
	if s.state.Lang == "" {
		s.state.Lang = model.LangZhCN
	}
	if s.state.Theme == "" {
		s.state.Theme = model.ThemeSystem
	}
	if s.state.Excludes == nil {
		s.state.Excludes = map[string][]string{}
	}

	// Self-heal any duplicate roots or duplicate cached projects from older state files.
	if len(s.state.Roots) > 1 {
		deduped := make([]string, 0, len(s.state.Roots))
		for _, r := range s.state.Roots {
			clean := filepath.Clean(r)
			dup := false
			for _, existing := range deduped {
				if sameDir(existing, clean) {
					dup = true
					break
				}
			}
			if !dup {
				deduped = append(deduped, clean)
			}
		}
		s.state.Roots = deduped
	}
	for k, cache := range s.state.Scans {
		cache.Path = filepath.Clean(cache.Path)
		cache.Projects = dedupeProjects(cache.Projects)
		s.state.Scans[k] = cache
	}

	return s, nil
}

// save writes the settings out. The caller holds the lock.
func (s *Store) save() error {
	data, err := json.MarshalIndent(s.state, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

// Roots returns the directories the scanner looks through.
func (s *Store) Roots() []model.Root {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Root, 0, len(s.state.Roots))
	for _, p := range s.state.Roots {
		excl := s.state.Excludes[p]
		var excludes []string
		if len(excl) > 0 {
			excludes = append([]string(nil), excl...)
		}
		out = append(out, model.Root{Path: p, Name: filepath.Base(p), Excludes: excludes})
	}
	return out
}

// RootExcludes returns the excluded subdirectory patterns for root.
func (s *Store) RootExcludes(root string) []string {
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = filepath.Clean(root)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	excl := s.state.Excludes[abs]
	if len(excl) == 0 {
		return nil
	}
	return append([]string(nil), excl...)
}

// SetRootExcludes sets the excluded subdirectory patterns for root.
func (s *Store) SetRootExcludes(root string, patterns []string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	cleaned := make([]string, 0, len(patterns))
	for _, pat := range patterns {
		pat = strings.Trim(filepath.ToSlash(strings.TrimSpace(pat)), "/")
		if pat != "" {
			cleaned = append(cleaned, pat)
		}
	}
	cleaned = model.Dedupe(cleaned)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Excludes == nil {
		s.state.Excludes = map[string][]string{}
	}
	if len(cleaned) == 0 {
		delete(s.state.Excludes, abs)
	} else {
		s.state.Excludes[abs] = cleaned
	}
	return s.save()
}

// AddRoot adds a directory to scan, unless it is already there.
func (s *Store) AddRoot(path string) (model.Root, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return model.Root{}, err
	}
	abs = filepath.Clean(abs)
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.state.Roots {
		if sameDir(p, abs) {
			return model.Root{Path: p, Name: filepath.Base(p)}, nil
		}
	}
	s.state.Roots = append(s.state.Roots, abs)
	return model.Root{Path: abs, Name: filepath.Base(abs)}, s.save()
}

// RemoveRoot takes a directory out of the scan. The labels of the projects
// under it are taken away with it, for they are not scanned any more.
func (s *Store) RemoveRoot(path string) error {
	abs, err := filepath.Abs(path)
	if err != nil {
		return err
	}
	abs = filepath.Clean(abs)
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.state.Roots[:0]
	for _, p := range s.state.Roots {
		if !sameDir(p, abs) {
			kept = append(kept, p)
		}
	}
	s.state.Roots = kept
	prefix := abs + string(filepath.Separator)
	for project := range s.state.ProjectTags {
		if strings.HasPrefix(project, prefix) {
			delete(s.state.ProjectTags, project)
		}
	}
	for project := range s.state.TagOff {
		if strings.HasPrefix(project, prefix) {
			delete(s.state.TagOff, project)
		}
	}
	for project := range s.state.Notes {
		if strings.HasPrefix(project, prefix) {
			delete(s.state.Notes, project)
		}
	}
	for project := range s.state.Pinned {
		if strings.HasPrefix(project, prefix) {
			delete(s.state.Pinned, project)
		}
	}
	for project := range s.state.Opened {
		if strings.HasPrefix(project, prefix) {
			delete(s.state.Opened, project)
		}
	}
	for k := range s.state.Scans {
		if sameDir(k, abs) {
			delete(s.state.Scans, k)
		}
	}
	for k := range s.state.Excludes {
		if sameDir(k, abs) {
			delete(s.state.Excludes, k)
		}
	}
	return s.save()
}

// SaveScan keeps what a scan found in a directory.
func (s *Store) SaveScan(cache model.ScanCache) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state.Scans == nil {
		s.state.Scans = map[string]model.ScanCache{}
	}
	if s.state.Lang == "" {
		s.state.Lang = model.LangZhCN
	}
	if s.state.Theme == "" {
		s.state.Theme = model.ThemeSystem
	}

	cache.Path = filepath.Clean(cache.Path)
	cache.Projects = dedupeProjects(cache.Projects)
	s.state.Scans[cache.Path] = cache
	return s.save()
}

// CachedScans are the scans kept for the directories.
func (s *Store) CachedScans() []model.ScanCache {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.ScanCache, 0, len(s.state.Scans))
	for _, cache := range s.state.Scans {
		out = append(out, cache)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}

// Tags returns every label, the built-in ones first.
func (s *Store) Tags() []model.Tag {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Tag, len(s.state.Tags))
	copy(out, s.state.Tags)
	return out
}

// CreateTag adds a label of the user's own.
func (s *Store) CreateTag(name, color, icon string) (model.Tag, error) {
	name = model.TrimSpace(name)
	if name == "" {
		return model.Tag{}, errEmptyTagName
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, t := range s.state.Tags {
		if t.Name == name {
			return t, nil
		}
	}
	if color == "" {
		color = "#64748b"
	}
	tag := model.Tag{Name: name, Color: color, Icon: icon}
	s.state.Tags = append(s.state.Tags, tag)
	return tag, s.save()
}

// UpdateTag changes the color and the icon of a label.
func (s *Store) UpdateTag(name, color, icon string) (model.Tag, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, tag := range s.state.Tags {
		if tag.Name != name {
			continue
		}
		if color != "" {
			s.state.Tags[i].Color = color
		}
		if icon != "" {
			s.state.Tags[i].Icon = icon
		}
		return s.state.Tags[i], s.save()
	}
	return model.Tag{}, errUnknownTag
}

// DeleteTag takes a label away, and clears it from the projects that have it.
func (s *Store) DeleteTag(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.state.Tags[:0]
	for _, t := range s.state.Tags {
		if t.Name != name {
			kept = append(kept, t)
		}
	}
	s.state.Tags = kept
	for path, tags := range s.state.ProjectTags {
		left := tags[:0]
		for _, t := range tags {
			if t != name {
				left = append(left, t)
			}
		}
		if len(left) == 0 {
			delete(s.state.ProjectTags, path)
		} else {
			s.state.ProjectTags[path] = left
		}
	}
	for path, tags := range s.state.TagOff {
		left := tags[:0]
		for _, t := range tags {
			if t != name {
				left = append(left, t)
			}
		}
		if len(left) == 0 {
			delete(s.state.TagOff, path)
		} else {
			s.state.TagOff[path] = left
		}
	}
	// A rule that put the label on is of no use without it.
	keptRules := s.state.Rules[:0]
	for _, rule := range s.state.Rules {
		if rule.Tag != name {
			keptRules = append(keptRules, rule)
		}
	}
	s.state.Rules = keptRules
	return s.save()
}

// ProjectTags returns the labels of the project at path.
func (s *Store) ProjectTags(path string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tags := s.state.ProjectTags[path]
	out := make([]string, len(tags))
	copy(out, tags)
	return out
}

// TagOff returns the labels the user turned off for the project at path.
func (s *Store) TagOff(path string) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	tags := s.state.TagOff[path]
	out := make([]string, len(tags))
	copy(out, tags)
	return out
}

// SetProjectTags puts the labels on the project at path: the ones the user
// set by hand, and the ones the user turned off.
func (s *Store) SetProjectTags(path string, tags []string, off []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(tags) == 0 {
		delete(s.state.ProjectTags, path)
	} else {
		s.state.ProjectTags[path] = append([]string(nil), tags...)
	}
	if len(off) == 0 {
		delete(s.state.TagOff, path)
	} else {
		s.state.TagOff[path] = append([]string(nil), off...)
	}
	return s.save()
}

// Note is what the user wrote about the project at path.
func (s *Store) Note(path string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.Notes[path]
}

// SetNote keeps what the user wrote about the project at path.
func (s *Store) SetNote(path string, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	note = model.TrimSpace(note)
	if note == "" {
		delete(s.state.Notes, path)
	} else {
		s.state.Notes[path] = note
	}
	return s.save()
}

// IsPinned tells that the user keeps the project at path at the top of the
// list.
func (s *Store) IsPinned(path string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.Pinned[path]
}

// SetPinned keeps the project at path at the top of the list, or takes it
// off the top.
func (s *Store) SetPinned(path string, pinned bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if pinned {
		s.state.Pinned[path] = true
	} else {
		delete(s.state.Pinned, path)
	}
	return s.save()
}

// PinnedPaths are the projects the user keeps at the top of the list.
func (s *Store) PinnedPaths() map[string]bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]bool, len(s.state.Pinned))
	for path, pinned := range s.state.Pinned {
		out[path] = pinned
	}
	return out
}

// Notes are what the user wrote about the projects.
func (s *Store) Notes() map[string]string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]string, len(s.state.Notes))
	for path, note := range s.state.Notes {
		out[path] = note
	}
	return out
}

// MarkOpened remembers that the project at path was opened.
func (s *Store) MarkOpened(path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Opened[path] = time.Now()
	return s.save()
}

// OpenedPaths are the projects that were opened, and when they were opened.
func (s *Store) OpenedPaths() map[string]time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make(map[string]time.Time, len(s.state.Opened))
	for path, when := range s.state.Opened {
		out[path] = when
	}
	return out
}

// TagRules returns the rules that label the projects on their own.
func (s *Store) TagRules() []model.TagRule {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.TagRule, len(s.state.Rules))
	copy(out, s.state.Rules)
	return out
}

// SaveTagRule puts a rule in, or changes one that is already there.
func (s *Store) SaveTagRule(rule model.TagRule) (model.TagRule, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, existing := range s.state.Rules {
		if existing.ID == rule.ID {
			s.state.Rules[i] = rule
			return rule, s.save()
		}
	}
	s.state.Rules = append(s.state.Rules, rule)
	return rule, s.save()
}

// DeleteTagRule takes a rule away.
func (s *Store) DeleteTagRule(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.state.Rules[:0]
	for _, rule := range s.state.Rules {
		if rule.ID != id {
			kept = append(kept, rule)
		}
	}
	s.state.Rules = kept
	return s.save()
}

// MaxDepth is how deep below a root the scanner looks.
func (s *Store) MaxDepth() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.MaxDepth
}

// SetMaxDepth changes how deep the scanner looks.
func (s *Store) SetMaxDepth(depth int) error {
	if depth < 1 {
		depth = 1
	}
	if depth > 12 {
		depth = 12
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.MaxDepth = depth
	return s.save()
}

// Settings are the things the user can change.
func (s *Store) Settings() model.Settings {
	s.mu.RLock()
	defer s.mu.RUnlock()
	sidebar := true
	if s.state.Sidebar != nil {
		sidebar = *s.state.Sidebar
	}
	return model.Settings{
		Lang:            s.state.Lang,
		Theme:           s.state.Theme,
		MaxDepth:        s.state.MaxDepth,
		Sidebar:         sidebar,
		Version:         mygo.App.Version(),
		DefaultEditor:   s.state.DefaultEditor,
		DefaultTerminal: s.state.DefaultTerminal,
		OpenAtLogin:     s.state.OpenAtLogin,
	}
}

// OpenAtLogin returns whether launching at login is remembered as enabled.
func (s *Store) OpenAtLogin() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state.OpenAtLogin
}

// SetOpenAtLogin saves whether launching at login is enabled.
func (s *Store) SetOpenAtLogin(open bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.OpenAtLogin = open
	return s.save()
}

// SetDefaultOpener sets the preferred editor or terminal ID.
func (s *Store) SetDefaultOpener(kind, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch kind {
	case "terminal":
		s.state.DefaultTerminal = strings.TrimSpace(id)
	default:
		s.state.DefaultEditor = strings.TrimSpace(id)
	}
	return s.save()
}

// DefaultOpener returns the preferred editor or terminal ID.
func (s *Store) DefaultOpener(kind string) string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if kind == "terminal" {
		return s.state.DefaultTerminal
	}
	return s.state.DefaultEditor
}

// CustomOpeners returns the user-defined openers.
func (s *Store) CustomOpeners() []model.CustomOpener {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.CustomOpener, len(s.state.CustomOpeners))
	copy(out, s.state.CustomOpeners)
	return out
}

// SaveCustomOpener adds or updates a user-defined opener.
func (s *Store) SaveCustomOpener(opener model.CustomOpener) (model.CustomOpener, error) {
	opener.Name = strings.TrimSpace(opener.Name)
	opener.Command = strings.TrimSpace(opener.Command)
	if opener.Kind != "terminal" {
		opener.Kind = "editor"
	}
	if opener.Name == "" || opener.Command == "" {
		return model.CustomOpener{}, errors.New("名称和命令不能为空")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, existing := range s.state.CustomOpeners {
		if existing.ID == opener.ID && opener.ID != "" {
			s.state.CustomOpeners[i] = opener
			return opener, s.save()
		}
	}
	if opener.ID == "" {
		opener.ID = "custom-" + strings.ReplaceAll(time.Now().UTC().Format("20060102150405.000000"), ".", "")
	}
	s.state.CustomOpeners = append(s.state.CustomOpeners, opener)
	return opener, s.save()
}

// DeleteCustomOpener removes a user-defined opener by ID.
func (s *Store) DeleteCustomOpener(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	kept := s.state.CustomOpeners[:0]
	for _, op := range s.state.CustomOpeners {
		if op.ID != id {
			kept = append(kept, op)
		}
	}
	s.state.CustomOpeners = kept
	if s.state.DefaultEditor == id {
		s.state.DefaultEditor = ""
	}
	if s.state.DefaultTerminal == id {
		s.state.DefaultTerminal = ""
	}
	return s.save()
}

// UpdateCachedProject updates a single project entry inside all owning cached
// scans without requiring a full directory rescan.
func (s *Store) UpdateCachedProject(project model.Project) error {
	targetKey := projectPathKey(project.Path)
	s.mu.Lock()
	defer s.mu.Unlock()
	updated := false
	for root, cache := range s.state.Scans {
		for i, existing := range cache.Projects {
			if projectPathKey(existing.Path) == targetKey {
				kept := project
				kept.Readme = ""
				kept.ReadmeName = ""
				kept.ReadmeTitle = ""
				kept.Note = ""
				kept.Pinned = false
				kept.LastOpened = ""
				cache.Projects[i] = kept
				s.state.Scans[root] = cache
				updated = true
			}
		}
	}
	if updated {
		return s.save()
	}
	return nil
}

// ExportBackup returns a portable snapshot of user configuration (tags, rules,
// notes, pinned projects, excludes, custom openers, defaults).
func (s *Store) ExportBackup() model.ConfigBackup {
	s.mu.RLock()
	defer s.mu.RUnlock()

	backup := model.ConfigBackup{
		Version:         1,
		ExportedAt:      time.Now().UTC(),
		Tags:            append([]model.Tag(nil), s.state.Tags...),
		Rules:           append([]model.TagRule(nil), s.state.Rules...),
		ProjectTags:     make(map[string][]string, len(s.state.ProjectTags)),
		TagOff:          make(map[string][]string, len(s.state.TagOff)),
		Notes:           make(map[string]string, len(s.state.Notes)),
		Pinned:          make(map[string]bool, len(s.state.Pinned)),
		Excludes:        make(map[string][]string, len(s.state.Excludes)),
		CustomOpeners:   append([]model.CustomOpener(nil), s.state.CustomOpeners...),
		DefaultEditor:   s.state.DefaultEditor,
		DefaultTerminal: s.state.DefaultTerminal,
	}
	for k, v := range s.state.ProjectTags {
		backup.ProjectTags[k] = append([]string(nil), v...)
	}
	for k, v := range s.state.TagOff {
		backup.TagOff[k] = append([]string(nil), v...)
	}
	for k, v := range s.state.Notes {
		backup.Notes[k] = v
	}
	for k, v := range s.state.Pinned {
		backup.Pinned[k] = v
	}
	for k, v := range s.state.Excludes {
		backup.Excludes[k] = append([]string(nil), v...)
	}
	return backup
}

// ImportBackup merges an exported ConfigBackup into the current store while
// keeping existing scan caches intact. It returns how many items were merged.
func (s *Store) ImportBackup(backup model.ConfigBackup) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	count := 0

	// Merge tags by name.
	existingTags := make(map[string]int, len(s.state.Tags))
	for i, tag := range s.state.Tags {
		existingTags[tag.Name] = i
	}
	for _, tag := range backup.Tags {
		tag.Name = model.TrimSpace(tag.Name)
		if tag.Name == "" || tag.Builtin {
			continue
		}
		if idx, ok := existingTags[tag.Name]; ok {
			s.state.Tags[idx] = tag
		} else {
			existingTags[tag.Name] = len(s.state.Tags)
			s.state.Tags = append(s.state.Tags, tag)
		}
		count++
	}

	// Merge rules by ID.
	existingRules := make(map[string]int, len(s.state.Rules))
	for i, rule := range s.state.Rules {
		existingRules[rule.ID] = i
	}
	for _, rule := range backup.Rules {
		if rule.ID == "" || rule.Tag == "" || len(rule.Patterns) == 0 {
			continue
		}
		if idx, ok := existingRules[rule.ID]; ok {
			s.state.Rules[idx] = rule
		} else {
			existingRules[rule.ID] = len(s.state.Rules)
			s.state.Rules = append(s.state.Rules, rule)
		}
		count++
	}

	for path, tags := range backup.ProjectTags {
		if len(tags) > 0 {
			s.state.ProjectTags[path] = model.Dedupe(append(s.state.ProjectTags[path], tags...))
			count++
		}
	}
	for path, off := range backup.TagOff {
		if len(off) > 0 {
			s.state.TagOff[path] = model.Dedupe(append(s.state.TagOff[path], off...))
		}
	}
	for path, note := range backup.Notes {
		note = model.TrimSpace(note)
		if note != "" {
			s.state.Notes[path] = note
			count++
		}
	}
	for path, pinned := range backup.Pinned {
		if pinned {
			s.state.Pinned[path] = true
			count++
		}
	}
	if s.state.Excludes == nil {
		s.state.Excludes = map[string][]string{}
	}
	for root, pats := range backup.Excludes {
		if len(pats) > 0 {
			s.state.Excludes[root] = model.Dedupe(append(s.state.Excludes[root], pats...))
			count++
		}
	}
	existingOpeners := make(map[string]int, len(s.state.CustomOpeners))
	for i, op := range s.state.CustomOpeners {
		existingOpeners[op.ID] = i
	}
	for _, op := range backup.CustomOpeners {
		if op.ID == "" || strings.TrimSpace(op.Name) == "" || strings.TrimSpace(op.Command) == "" {
			continue
		}
		if idx, ok := existingOpeners[op.ID]; ok {
			s.state.CustomOpeners[idx] = op
		} else {
			existingOpeners[op.ID] = len(s.state.CustomOpeners)
			s.state.CustomOpeners = append(s.state.CustomOpeners, op)
		}
		count++
	}
	if backup.DefaultEditor != "" {
		s.state.DefaultEditor = backup.DefaultEditor
	}
	if backup.DefaultTerminal != "" {
		s.state.DefaultTerminal = backup.DefaultTerminal
	}
	return count, s.save()
}

// SetSidebar sets whether the navigation on the left is shown.
func (s *Store) SetSidebar(open bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	value := open
	s.state.Sidebar = &value
	return s.save()
}

// SetLanguage sets the language of the interface.
func (s *Store) SetLanguage(lang string) error {
	switch lang {
	case model.LangZhCN, model.LangZhTW, model.LangJaJP, model.LangEnUS:
	default:
		return errUnknownLang
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Lang = lang
	return s.save()
}

// SetTheme sets how the app is shown.
func (s *Store) SetTheme(theme string) error {
	switch theme {
	case model.ThemeSystem, model.ThemeLight, model.ThemeDark:
	default:
		return errUnknownTheme
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Theme = theme
	return s.save()
}
