// Package model holds the structures the frontend and the backend share.
// Everything here is data: the app's own logic lives in the packages around
// it, so that the shape of the data and the work done with it stay apart.
package model

import (
	"strings"
	"time"
	"unicode/utf8"
)

// CleanUTF8 returns s unchanged when it is already valid UTF-8 (zero
// allocations), and replaces any invalid byte sequences otherwise so strict
// JSON encoders (encoding/json/v2 / jsontext) never fail on arbitrary disk data.
func CleanUTF8(s string) string {
	if utf8.ValidString(s) {
		return s
	}
	return strings.ToValidUTF8(s, "\uFFFD")
}

func cleanUTF8Slice(items []string) {
	for i, s := range items {
		if !utf8.ValidString(s) {
			items[i] = strings.ToValidUTF8(s, "\uFFFD")
		}
	}
}

// SanitizeUTF8 ensures every string field inside Project is valid UTF-8.
func (p *Project) SanitizeUTF8() {
	p.Path = CleanUTF8(p.Path)
	p.Name = CleanUTF8(p.Name)
	p.NameSource = CleanUTF8(p.NameSource)
	p.Remote = CleanUTF8(p.Remote)
	p.RemoteWeb = CleanUTF8(p.RemoteWeb)
	p.Host = CleanUTF8(p.Host)
	p.Owner = CleanUTF8(p.Owner)
	p.Branch = CleanUTF8(p.Branch)
	p.PrimaryLang = CleanUTF8(p.PrimaryLang)
	p.Ecosystem = CleanUTF8(p.Ecosystem)
	p.WorktreeMain = CleanUTF8(p.WorktreeMain)
	p.GitEmail = CleanUTF8(p.GitEmail)
	p.Readme = CleanUTF8(p.Readme)
	p.ReadmeName = CleanUTF8(p.ReadmeName)
	p.ReadmeTitle = CleanUTF8(p.ReadmeTitle)
	p.Note = CleanUTF8(p.Note)
	p.GitStamp = CleanUTF8(p.GitStamp)

	cleanUTF8Slice(p.Stack)
	cleanUTF8Slice(p.Manifests)
	cleanUTF8Slice(p.Dependencies)
	cleanUTF8Slice(p.EnvFiles)
	cleanUTF8Slice(p.Tags)
	cleanUTF8Slice(p.ManualTags)
	cleanUTF8Slice(p.AutoTags)
	cleanUTF8Slice(p.OffTags)

	for i := range p.AIModels {
		p.AIModels[i].Name = CleanUTF8(p.AIModels[i].Name)
		p.AIModels[i].Path = CleanUTF8(p.AIModels[i].Path)
		p.AIModels[i].Format = CleanUTF8(p.AIModels[i].Format)
	}
	for i := range p.DepGroups {
		p.DepGroups[i].Path = CleanUTF8(p.DepGroups[i].Path)
	}
	if p.State != nil {
		p.State.Path = CleanUTF8(p.State.Path)
		p.State.Branch = CleanUTF8(p.State.Branch)
		p.State.LastCommitMessage = CleanUTF8(p.State.LastCommitMessage)
	}
	if len(p.DirStamps) > 0 {
		for k, v := range p.DirStamps {
			ck, cv := CleanUTF8(k), CleanUTF8(v)
			if ck != k {
				delete(p.DirStamps, k)
			}
			if ck != k || cv != v {
				p.DirStamps[ck] = cv
			}
		}
	}
}

// ScanOptions are the options of one scan.
type ScanOptions struct {
	// Root is the directory to scan. When it is empty, every directory the
	// user has added is scanned.
	Root string `json:"root"`
	// MaxDepth is how deep below a root the scanner looks for projects.
	MaxDepth int `json:"maxDepth"`
	// IncludeHidden walks into directories whose names start with a dot.
	IncludeHidden bool `json:"includeHidden"`
	// IncludeGoCache measures the dependencies a Go project keeps in the
	// shared module cache, which live outside the project.
	IncludeGoCache bool `json:"includeGoCache"`
	// Force bypasses incremental directory/git caches and re-measures
	// everything from scratch on disk.
	Force bool `json:"force,omitempty"`
}

// Language is how much of a project is written in one language.
type Language struct {
	Name  string `json:"name"`
	Files int    `json:"files"`
	Size  int64  `json:"size"`
	Color string `json:"color"`
}

// DepGroup is one kind of special directory, and the space it takes.
type DepGroup struct {
	// Class is what the directory is: deps, build, vcs, ide or cache.
	Class string `json:"class"`
	// Tool is the one that owns it: node, jetbrains, git and so on.
	Tool string `json:"tool"`
	Size int64  `json:"size"`
	// Count is how many such directories there are.
	Count int `json:"count"`
	// Path is one of them.
	Path string `json:"path"`
}

// Project is a project the scanner found under a root.
type Project struct {
	Path string `json:"path"`
	// Name is the repository name, or the folder's name when the project has
	// no git configuration.
	Name string `json:"name"`
	// NameSource is "git" or "folder".
	NameSource string `json:"nameSource"`
	Remote     string `json:"remote"`
	// RemoteWeb is the address of the repository in a browser, when the
	// remote is on a server the browser can open.
	RemoteWeb string `json:"remoteWeb"`
	Host      string `json:"host"`
	Owner     string `json:"owner"`
	Branch    string `json:"branch"`
	HasGit    bool   `json:"hasGit"`

	// SourceSize is the size of the project's own code.
	SourceSize int64 `json:"sourceSize"`
	// DepSize is the size of the dependencies the project keeps on disk.
	DepSize int64 `json:"depSize"`
	// BuildSize is the size of what building the project leaves behind.
	BuildSize int64 `json:"buildSize"`
	// VCSSize is the size of the project's git directory.
	VCSSize int64 `json:"vcsSize"`
	// IDESize is the size of the settings of an editor.
	IDESize int64 `json:"ideSize"`
	// CacheSize is the size of the caches and the junk.
	CacheSize int64 `json:"cacheSize"`
	// TotalSize is everything above together.
	TotalSize int64 `json:"totalSize"`
	// GoCacheSize is the space the project's Go dependencies take in the
	// shared module cache.
	GoCacheSize int64 `json:"goCacheSize"`

	FileCount   int        `json:"fileCount"`
	PrimaryLang string     `json:"primaryLang"`
	Languages   []Language `json:"languages"`
	Ecosystem    string     `json:"ecosystem"`
	Stack        []string   `json:"stack"`
	Manifests    []string   `json:"manifests"`
	Dependencies []string   `json:"dependencies,omitempty"`
	// IsWorktree tells that this project is a linked git worktree, not a
	// standalone clone.
	IsWorktree bool `json:"isWorktree,omitempty"`
	// WorktreeMain is the path of the main repository when IsWorktree is true.
	WorktreeMain string `json:"worktreeMain,omitempty"`
	// GitEmail is the project-local git user.email when configured in
	// .git/config.
	GitEmail string `json:"gitEmail,omitempty"`
	// EnvFiles lists local .env* files present in the project root.
	EnvFiles []string `json:"envFiles,omitempty"`

	Readme      string `json:"readme"`
	ReadmeName  string `json:"readmeName"`
	ReadmeTitle string `json:"readmeTitle"`

	DepGroups []DepGroup `json:"depGroups"`
	// Tags are all the labels of the project: the ones the user put on by
	// hand, and the ones the rules of the user put on.
	Tags []string `json:"tags"`
	// ManualTags are the labels the user put on by hand.
	ManualTags []string `json:"manualTags"`
	// AutoTags are the labels the rules put on.
	AutoTags []string `json:"autoTags"`
	// OffTags are the labels the rules would put on, but the user turned
	// off for this project.
	OffTags  []string  `json:"offTags"`
	Modified time.Time `json:"modified"`
	// LastFile is when the newest file of the project was written. It is
	// a better sign of how alive the project is than the folder itself,
	// whose time changes only when something is added or taken away.
	LastFile time.Time `json:"lastFile"`

	// AIModels are the files of the project that hold the weights of a
	// model.
	AIModels []AIModel `json:"aiModels"`
	// AIModelSize is how much space those files take together.
	AIModelSize int64 `json:"aiModelSize"`

	// Note is what the user wrote about the project.
	Note string `json:"note"`
	// Pinned tells that the user keeps the project at the top of the list.
	Pinned bool `json:"pinned"`
	// LastOpened is when the project was last opened in an editor.
	LastOpened string `json:"lastOpened"`
	// State is what git said about the project, when it was looked at.
	State *ProjectState `json:"state,omitempty"`
	// DirStamps records lightweight fingerprints of special directories (such
	// as node_modules, target, .git) so subsequent scans can reuse unchanged
	// directory sizes without re-walking tens of thousands of files.
	DirStamps map[string]string `json:"dirStamps,omitempty"`
	// GitStamp records a lightweight fingerprint of git metadata files so
	// unchanged repositories can reuse their cached ProjectState.
	GitStamp string `json:"gitStamp,omitempty"`
}

// ScanCache is what a scan found in one directory, kept so that the app can
// show it without scanning again.
type ScanCache struct {
	Path      string    `json:"path"`
	ScannedAt time.Time `json:"scannedAt"`
	// Duration is how many milliseconds the scan took.
	Duration int64 `json:"duration"`
	// Projects are the projects that were found.
	Projects []Project `json:"projects"`
	// Folder is where the space of the directory goes.
	Folder *FolderAnalysis `json:"folder,omitempty"`
}

// SpaceChange is a project whose size changed between two scans.
type SpaceChange struct {
	Path   string `json:"path"`
	Name   string `json:"name"`
	Before int64  `json:"before"`
	After  int64  `json:"after"`
}

// ScanDiff tells what changed since the last scan.
type ScanDiff struct {
	Added   []string      `json:"added"`
	Removed []string      `json:"removed"`
	Grown   []SpaceChange `json:"grown"`
	Shrunk  []SpaceChange `json:"shrunk"`
	// Empty tells that nothing changed.
	Empty bool `json:"empty"`
}

// IsEmpty tells that nothing changed.
func (d ScanDiff) IsEmpty() bool {
	return len(d.Added) == 0 && len(d.Removed) == 0 && len(d.Grown) == 0 && len(d.Shrunk) == 0
}

// ReadmeInfo is the README of a project, read when it is asked for.
type ReadmeInfo struct {
	Name    string `json:"name"`
	Content string `json:"content"`
	Title   string `json:"title"`
}

// ScanSummary tells what the scans that were kept found, and when they ran.
type ScanSummary struct {
	Path      string    `json:"path"`
	ScannedAt time.Time `json:"scannedAt"`
	// Duration is how many milliseconds the scan took.
	Duration int64 `json:"duration"`
	// Projects is how many projects were found.
	Projects int `json:"projects"`
	// Size is how much space they take together.
	Size int64 `json:"size"`
}

// The languages the app speaks, and the themes it can be shown in.
const (
	LangZhCN = "zh-CN"
	LangZhTW = "zh-TW"
	LangJaJP = "ja-JP"
	LangEnUS = "en-US"

	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

// Settings are the things the user can change.
type Settings struct {
	// Lang is the language of the interface: zh-CN or en-US.
	Lang string `json:"lang"`
	// Theme is how the app is shown: system, light or dark.
	Theme string `json:"theme"`
	// MaxDepth is how deep below a root the scanner looks.
	MaxDepth int `json:"maxDepth"`
	// Sidebar tells whether the navigation on the left is shown.
	Sidebar bool `json:"sidebar"`
	// Version is the version of the app.
	Version string `json:"version"`
	// DefaultEditor is the ID of the user's preferred editor.
	DefaultEditor string `json:"defaultEditor"`
	// DefaultTerminal is the ID of the user's preferred terminal.
	DefaultTerminal string `json:"defaultTerminal"`
	// OpenAtLogin tells whether the app starts automatically when the user logs in.
	OpenAtLogin bool `json:"openAtLogin"`
}

// CustomOpener is a user-defined command to open a project in an editor or
// terminal.
type CustomOpener struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	// Kind is "editor" or "terminal".
	Kind    string `json:"kind"`
	// Command is the executable or command template (e.g. "nvim {path}").
	Command string `json:"command"`
}

// GitBranch is one local branch of a project.
type GitBranch struct {
	Name string `json:"name"`
	// Short is the short hash of the tip of the branch.
	Short string `json:"short"`
	// Message is the first line of the commit at the tip.
	Message string `json:"message"`
	Date    string `json:"date"`
	// Current tells that the branch is the one that is checked out.
	Current bool `json:"current"`
	// Ahead is how many commits the branch has that the remote does not.
	Ahead int `json:"ahead"`
}

// Commit is one entry of the history of a project.
type Commit struct {
	Hash   string `json:"hash"`
	Short  string `json:"short"`
	Author string `json:"author"`
	Email  string `json:"email"`
	Date   string `json:"date"`
	// Message is the first line of the commit message.
	Message string `json:"message"`
	// Local tells that the commit is only on this machine: it is not on
	// the remote yet.
	Local bool `json:"local"`
}

// GitLog is the history of a project.
type GitLog struct {
	// Branches are the local branches, the one that is checked out first.
	Branches []GitBranch `json:"branches"`
	// Branch is the branch that is checked out.
	Branch string `json:"branch"`
	// Remote is the name of the remote, and RemoteBranch the branch it
	// follows.
	Remote       string `json:"remote"`
	RemoteBranch string `json:"remoteBranch"`
	// Commits are the last commits of the branch, the newest first.
	Commits []Commit `json:"commits"`
	// Ahead is how many commits are not on the remote yet, and Behind how
	// many the remote has that are not here.
	Ahead  int `json:"ahead"`
	Behind int `json:"behind"`
}

// Tag is a label the user puts on projects, such as 个人项目 or 公司项目.
type Tag struct {
	Name string `json:"name"`
	// Color is the tag's color, as #rrggbb.
	Color string `json:"color"`
	// Icon is the name of the icon the tag is shown with.
	Icon string `json:"icon"`
	// Builtin marks the labels the app used to ship with. They are taken
	// away when the settings are read, for the labels are the user's own
	// now.
	Builtin bool `json:"builtin,omitempty"`
}

// Root is a directory the scanner looks through.
type Root struct {
	Path     string   `json:"path"`
	Name     string   `json:"name"`
	Excludes []string `json:"excludes,omitempty"`
}

// The places a rule can look at.
const (
	// RuleRemote looks at the address of the remote repository.
	RuleRemote = "remote"
	// RuleOwner looks at the user or the organisation the repository
	// belongs to: the part between the name of the server and the name of
	// the repository. It is the same on github, on gitee and on gitlab.
	RuleOwner = "owner"
	// RulePath looks at where the project is on this machine.
	RulePath = "path"
	// RuleAny looks at all of them.
	RuleAny = "any"
)

// TagRule is a rule that puts a label on the projects that match it. It
// saves typing the same label on the same kind of project again and again:
// a rule that says "the address of the remote holds my company" puts the
// company label on every project of the company, and on the open source
// projects the user takes part in, when there is a rule for those as well.
type TagRule struct {
	// ID tells the rules apart.
	ID string `json:"id"`
	// Tag is the label the rule puts on the projects it matches.
	Tag string `json:"tag"`
	// Field is what the rule looks at: "remote", "path" or "any".
	Field string `json:"field"`
	// Patterns are the strings to look for. Any one of them is enough, so
	// a rule may hold several of them.
	Patterns []string `json:"patterns"`
	// Enabled tells whether the rule is used.
	Enabled bool `json:"enabled"`
	// Matches is how many projects the rule matches right now. It is
	// worked out when the rules are asked for, and not kept.
	Matches int `json:"matches"`
}

// ProjectState is what git says about the state of a project: whether there
// is work in it that is not finished.
type ProjectState struct {
	Path string `json:"path"`
	// HasGit tells that the project is a git repository.
	HasGit bool `json:"hasGit"`
	// Branch is the branch that is checked out.
	Branch string `json:"branch"`
	// Dirty tells that the working tree has changes that are not committed.
	Dirty bool `json:"dirty"`
	// Changed is how many files in the working tree are changed.
	Changed int `json:"changed"`
	// Untracked is how many untracked files exist in the working tree.
	Untracked int `json:"untracked,omitempty"`
	// Unpushed is how many commits of the branch are on no remote yet.
	Unpushed int `json:"unpushed"`
	// Behind is how many commits the remote has that the branch does not.
	Behind int `json:"behind"`
	// NoRemote tells that the project has no remote: its code is on this
	// machine only.
	NoRemote bool `json:"noRemote"`
	// LastCommit is when the last commit was made.
	LastCommit time.Time `json:"lastCommit"`
	// LastCommitMessage is the first line of the message of the last commit.
	LastCommitMessage string `json:"lastCommitMessage"`
	// CheckedAt is when this state was worked out.
	CheckedAt time.Time `json:"checkedAt"`
}

// NeedsAttention tells that something in the project is waiting for the
// user: work that is not committed, commits that are not pushed, or commits
// that came in from the remote.
func (s ProjectState) NeedsAttention() bool {
	return s.Dirty || s.Unpushed > 0 || s.Behind > 0
}

// ProjectMeta is what the app keeps about a project besides what the scan
// found: the words the user wrote about it, whether it is kept at the top
// of the list, when it was opened last, and what git said about it.
type ProjectMeta struct {
	// Note is what the user wrote about the project.
	Note string `json:"note"`
	// Pinned tells that the user keeps the project at the top of the list.
	Pinned bool `json:"pinned"`
	// LastOpened is when the project was opened in an editor.
	LastOpened string `json:"lastOpened"`
	// State is what git said about the project, when it was looked at.
	State *ProjectState `json:"state,omitempty"`
	// DirStamps records lightweight fingerprints of special directories (such
	// as node_modules, target, .git) so subsequent scans can reuse unchanged
	// directory sizes without re-walking tens of thousands of files.
	DirStamps map[string]string `json:"dirStamps,omitempty"`
	// GitStamp records a lightweight fingerprint of git metadata files so
	// unchanged repositories can reuse their cached ProjectState.
	GitStamp string `json:"gitStamp,omitempty"`
}

// The classes a special directory falls into. They are keys, so that the
// page can show them in its own language.
const (
	ClassSource = "source" // the code itself
	ClassDeps   = "deps"   // the dependencies
	ClassBuild  = "build"  // what building leaves behind
	ClassVCS    = "vcs"    // the history of the project
	ClassIDE    = "ide"    // the settings of an editor
	ClassCache  = "cache"  // caches and the junk the system leaves
)

// DirClass is what a directory is, and whose it is.
type DirClass struct {
	Class string `json:"class"`
	Tool  string `json:"tool"`
}

// StackInfo is what technologies a project is built with.
type StackInfo struct {
	Ecosystem    string
	Stack        []string
	Manifests    []string
	Dependencies []string
}

// AIModel is a file that holds the weights of a model.
type AIModel struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	// Format is the kind of the file, such as GGUF or PyTorch.
	Format string `json:"format"`
}

// SpaceOptions are the options of a space analysis.
type SpaceOptions struct {
	// MaxDepth is how deep the tree of directories goes.
	MaxDepth int `json:"maxDepth"`
	// MaxChildren is how many children a directory keeps before the rest
	// are counted together as one.
	MaxChildren int `json:"maxChildren"`
	// IncludeDeps measures the dependency and build directories too.
	IncludeDeps bool `json:"includeDeps"`
}

// SpaceNode is a file or a directory, with the space it takes.
type SpaceNode struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	// Kind is "dir", "file" or "other".
	Kind string `json:"kind"`
	// Category is source, deps, build, vcs, ide or cache.
	Category string `json:"category"`
	// Tool is the one the directory belongs to, for the ones that are
	// known: node, jetbrains, git and so on.
	Tool     string       `json:"tool"`
	Language string       `json:"language"`
	Children []*SpaceNode `json:"children"`
}

// SpaceSlice is one part of the space of a project.
type SpaceSlice struct {
	Name  string `json:"name"`
	Size  int64  `json:"size"`
	Color string `json:"color"`
	// Kind is the category of the part, or "language".
	Kind string `json:"kind"`
}

// SpaceAnalysis is where the space of a project goes.
type SpaceAnalysis struct {
	Path       string       `json:"path"`
	Total      int64        `json:"total"`
	Files      int          `json:"files"`
	Dirs       int          `json:"dirs"`
	Truncated  bool         `json:"truncated"`
	Tree       *SpaceNode   `json:"tree"`
	ByCategory []SpaceSlice `json:"byCategory"`
	ByLanguage []SpaceSlice `json:"byLanguage"`
}

// FolderEntry is one thing in a folder: a project, a directory or a file.
type FolderEntry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
	// IsProject tells the projects from the directories that hold none.
	IsProject bool `json:"isProject"`
	Files     int  `json:"files"`
}

// FolderAnalysis is where the space of a folder goes.
type FolderAnalysis struct {
	Path string `json:"path"`
	Name string `json:"name"`
	// Total is the size of everything in the folder.
	Total int64 `json:"total"`
	// Entries are the things in the folder, the biggest first.
	Entries []FolderEntry `json:"entries"`
	// ByCategory is how the space of the folder is divided up.
	ByCategory []SpaceSlice `json:"byCategory"`
	// ByLanguage is how much of it is written in which language.
	ByLanguage []SpaceSlice `json:"byLanguage"`
}

// ReclaimOptions are the options of a reclaim report.
type ReclaimOptions struct {
	// TopFiles is how many of the biggest files are told.
	TopFiles int `json:"topFiles"`
	// StaleDays is how long a project may sit without a commit before it
	// is called stale.
	StaleDays int `json:"staleDays"`
}

// DuplicateCopy is one copy of a project.
type DuplicateCopy struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
	// Root is the directory the copy was scanned under.
	Root     string    `json:"root"`
	Modified time.Time `json:"modified"`
}

// DuplicateGroup is a project that is in more than one place.
type DuplicateGroup struct {
	// Name is the name of the repository.
	Name string `json:"name"`
	// Remote is the address of the repository.
	Remote string `json:"remote"`
	// Copies are the places it is in, the one worth keeping first.
	Copies []DuplicateCopy `json:"copies"`
	// Keep is the path of the copy that is worth keeping.
	Keep string `json:"keep"`
	// Reclaim is how much space the other copies take.
	Reclaim int64 `json:"reclaim"`
}

// CacheEntry is one of the caches of the machine.
type CacheEntry struct {
	// Key tells which cache it is, so that the page can name it in its
	// own language.
	Key string `json:"key"`
	// Path is where the cache is.
	Path string `json:"path"`
	// Size is how much space it takes.
	Size int64 `json:"size"`
	// Files is how many files are in it.
	Files int `json:"files"`
	// Exists tells whether the cache is on this machine.
	Exists bool `json:"exists"`
	// CleanCommand is the official CLI command recommended to clean this cache.
	CleanCommand string `json:"cleanCommand"`
	// CanTrash tells whether this cache directory is a pure ephemeral cache
	// that can be safely moved to the system trash directly.
	CanTrash bool `json:"canTrash"`
}

// CleanableDir is a regeneratable dependency, build or cache directory inside
// a project that passed safety checks (manifest/context match and no git
// tracked files).
type CleanableDir struct {
	Path        string `json:"path"`
	ProjectPath string `json:"projectPath"`
	ProjectName string `json:"projectName"`
	Root        string `json:"root"`
	Name        string `json:"name"`
	Class       string `json:"class"`
	Tool        string `json:"tool"`
	Size        int64  `json:"size"`
	Days        int    `json:"days"`
	Stale       bool   `json:"stale"`
}

// TrashItemError reports why one path was not moved to the system trash.
type TrashItemError struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// TrashResult summarizes moving cleanable directories to the system trash.
type TrashResult struct {
	Trashed []string         `json:"trashed"`
	Failed  []TrashItemError `json:"failed"`
	Freed   int64            `json:"freed"`
}

// ConfigBackup is the portable user configuration exported or imported as JSON.
type ConfigBackup struct {
	Version         int                 `json:"version"`
	ExportedAt      time.Time           `json:"exportedAt"`
	Tags            []Tag               `json:"tags"`
	Rules           []TagRule           `json:"rules"`
	ProjectTags     map[string][]string `json:"projectTags"`
	TagOff          map[string][]string `json:"tagOff"`
	Notes           map[string]string   `json:"notes"`
	Pinned          map[string]bool     `json:"pinned"`
	Excludes        map[string][]string `json:"excludes,omitempty"`
	CustomOpeners   []CustomOpener      `json:"customOpeners,omitempty"`
	DefaultEditor   string              `json:"defaultEditor,omitempty"`
	DefaultTerminal string              `json:"defaultTerminal,omitempty"`
}

// BackupResult summarizes an export or import operation.
type BackupResult struct {
	Path     string `json:"path"`
	Canceled bool   `json:"canceled"`
	Count    int    `json:"count"`
}

// StaleProject is a project that has not been touched for a long time.
type StaleProject struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	// Root is the directory the project was scanned under.
	Root string `json:"root"`
	// Remote is the address of the repository. It is empty when the code
	// is only on this machine.
	Remote string `json:"remote"`
	// LastCommit is when the last commit was made.
	LastCommit time.Time `json:"lastCommit"`
	// Days is how many days ago that was.
	Days int `json:"days"`
	// Local tells that the code is only on this machine, and that there
	// is nowhere else to get it from.
	Local bool `json:"local"`
}

// BigFile is one of the biggest files of the projects.
type BigFile struct {
	Path string `json:"path"`
	Name string `json:"name"`
	Size int64  `json:"size"`
	// Project is the project the file belongs to.
	Project string `json:"project"`
	// Root is the directory the project was scanned under.
	Root string `json:"root"`
}

// ReclaimReport is what can be taken back.
type ReclaimReport struct {
	// Duplicates are the projects that are in more than one place.
	Duplicates []DuplicateGroup `json:"duplicates"`
	// Caches are the caches of the machine.
	Caches []CacheEntry `json:"caches"`
	// Stale are the projects that have not been touched for a long time.
	Stale []StaleProject `json:"stale"`
	// BigFiles are the biggest files of the projects.
	BigFiles []BigFile `json:"bigFiles"`
	// Cleanable are regeneratable dependency/build/cache directories inside
	// projects that passed safety validation.
	Cleanable []CleanableDir `json:"cleanable"`
	// CleanableSize is the total size of Cleanable directories.
	CleanableSize int64 `json:"cleanableSize"`
	// Duplicated is how much space the copies that are not needed take.
	Duplicated int64 `json:"duplicated"`
	// Cached is how much space the caches of the machine take.
	Cached int64 `json:"cached"`
	// Reclaim is how much space can be taken back.
	Reclaim int64 `json:"reclaim"`
	// ScannedAt is when the report was made.
	ScannedAt time.Time `json:"scannedAt"`
	// Canceled tells that the report was stopped before it was done.
	Canceled bool `json:"canceled"`
}

// ReclaimProgress says how far a reclaim report has come.
type ReclaimProgress struct {
	// ID tells the reports apart, so that the page ignores the progress of
	// a report it has already replaced.
	ID int64 `json:"id"`
	// Phase is what is being done: files, caches or git.
	Phase string `json:"phase"`
	// Done and Total say how many projects have been looked at.
	Done  int `json:"done"`
	Total int `json:"total"`
	// Current is the project being looked at.
	Current string `json:"current"`
	// Elapsed is how many milliseconds the report has taken.
	Elapsed int64 `json:"elapsed"`
}

// Dedupe takes the repeated entries away, keeping the first of each.
func Dedupe(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := items[:0]
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// TrimSpace removes the spaces around a name.
func TrimSpace(s string) string {
	return strings.TrimSpace(s)
}

// VersionRelease is one published version.
type VersionRelease struct {
	// Version is the number of the release, such as 0.1.0-beta.
	Version string `json:"version"`
	// Date is the day it was published.
	Date string `json:"date"`
	// Notes say what the version brings, by language.
	Notes map[string][]string `json:"notes"`
}

// VersionRecord is the record of the versions that were published.
type VersionRecord struct {
	// Latest is the version that is out now.
	Latest string `json:"latest"`
	// Releases are the published versions, newest first.
	Releases []VersionRelease `json:"releases"`
}

// UpdateInfo says whether there is a version that is newer than the one
// that runs.
type UpdateInfo struct {
	// Current is the version that runs.
	Current string `json:"current"`
	// Latest is the newest version that was published.
	Latest string `json:"latest"`
	// Newer tells whether the newest one is newer than this one.
	Newer bool `json:"newer"`
	// Date is the day the newest version was published.
	Date string `json:"date"`
	// Notes say what the newest version brings, by language.
	Notes map[string][]string `json:"notes"`
	// URL is where the installers are.
	URL string `json:"url"`
}
