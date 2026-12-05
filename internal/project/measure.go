// Package project finds the projects under a directory, measures them, and
// tells which technologies they are built with. Everything is read from the
// files on disk; nothing is sent anywhere.
package project

import (
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/go-enry/go-enry/v2"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// maxLanguageFileSize is the size a file may have before it is counted for
// the languages of a project, so that a large binary does not drown the
// language it happens to have the extension of.
const maxLanguageFileSize = 2 << 20

// maxReadmeSize is how much of a README the app reads when opened on demand.
const maxReadmeSize = 512 << 10

// maxReadmeHeaderSize is how much of a README the scanner peeks to extract
// the title during a directory scan without pulling full README bodies into
// memory or over IPC.
const maxReadmeHeaderSize = 4 << 10

// readDirUnsorted reads all directory entries without sorting them. For large
// directories such as node_modules or target, skipping alphabetical sorting
// avoids substantial CPU and allocation overhead.
func readDirUnsorted(dir string) ([]os.DirEntry, error) {
	f, err := os.Open(dir)
	if err != nil {
		return nil, err
	}
	entries, err := f.ReadDir(-1)
	_ = f.Close()
	return entries, err
}

// MeasureDirSize adds up the size of every file under dir using an unsorted
// directory walk.
func MeasureDirSize(dir string) int64 {
	size, _ := MeasurePlainDir(dir)
	return size
}

// MeasurePlainDir measures a directory that holds no project using an unsorted
// directory walk.
func MeasurePlainDir(dir string) (size int64, files int) {
	return MeasurePlainDirSkipping(dir, nil, nil)
}

// MeasurePlainDirSkipping walks dir without sorting entries, skipping any
// directory whose full path is in skipPaths or matches shouldSkip(path, name).
func MeasurePlainDirSkipping(dir string, skipPaths map[string]bool, shouldSkip func(path, name string) bool) (size int64, files int) {
	stack := []string{dir}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		entries, err := readDirUnsorted(cur)
		if err != nil {
			continue
		}
		for _, d := range entries {
			name := d.Name()
			if d.IsDir() {
				child := filepath.Join(cur, name)
				if skipPaths != nil && skipPaths[child] {
					continue
				}
				if shouldSkip != nil && shouldSkip(child, name) {
					continue
				}
				stack = append(stack, child)
				continue
			}
			info, err := d.Info()
			if err != nil {
				continue
			}
			size += info.Size()
			files++
		}
	}
	return size, files
}

// LanguageOf tells which language a file is written in, by its name. Several
// languages may share an extension, such as .cs, which is both Smalltalk
// and C#; the one the file most likely is wins.
func LanguageOf(name string) (string, bool) {
	ext := filepath.Ext(name)
	if ext == "" {
		// A file whose name says what it is: Makefile, Dockerfile.
		lang, _ := enry.GetLanguageByFilename(name)
		return lang, lang != ""
	}
	if cached, ok := languageCache.Load(ext); ok {
		lang := cached.(string)
		return lang, lang != ""
	}
	lang := resolveLanguage(ext, name)
	languageCache.Store(ext, lang)
	return lang, lang != ""
}

// languageCache keeps what every extension turned out to be.
var languageCache sync.Map

// resolveLanguage picks the language of an extension.
func resolveLanguage(ext, name string) string {
	candidates := enry.GetLanguages(name, nil)
	for _, c := range candidates {
		if preferredLanguages[c] {
			return c
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}

// preferredLanguages are the languages a name stands for most of the time,
// when several of them share an extension.
var preferredLanguages = map[string]bool{
	"Markdown": true, "TypeScript": true, "JavaScript": true, "Go": true, "Python": true,
	"Rust": true, "Java": true, "Kotlin": true, "Ruby": true, "PHP": true, "C": true,
	"C++": true, "C#": true, "Swift": true, "Shell": true, "SQL": true, "HTML": true,
	"CSS": true, "SCSS": true, "JSON": true, "YAML": true, "TOML": true, "XML": true,
	"Text": true, "Vue": true, "Svelte": true, "Dart": true, "Elixir": true,
	"Haskell": true, "Scala": true, "Perl": true, "Lua": true, "Zig": true,
	"Objective-C": true, "Groovy": true, "PowerShell": true, "Batchfile": true,
	"Vim Script": true, "TeX": true, "Makefile": true, "Dockerfile": true,
	"CSV": true, "SVG": true, "INI": true, "Prisma": true, "Protocol Buffer": true,
	"Gradle": true, "Gherkin": true, "Meson": true, "Nix": true, "HCL": true,
	"Smalltalk": false, "MATLAB": false,
}

// markupLanguages are the languages that hold data or markup rather than
// code, so they never are the main language of a project.
var markupLanguages = map[string]bool{
	"JSON": true, "YAML": true, "TOML": true, "XML": true, "Markdown": true,
	"HTML": true, "CSS": true, "SCSS": true, "Text": true, "SVG": true,
	"CSV": true, "Makefile": true, "Dockerfile": true, "INI": true,
	"Properties": true, "XML Property List": true, "Ignore List": true,
	"Dotenv": true, "Rich Text Format": true,
}

// specialDirStamp builds a fast lightweight stamp for a special directory
// (node_modules, target, .git, .venv, etc.) without walking its full subtree.
func specialDirStamp(path, class, projectDir string) string {
	st, err := os.Stat(path)
	if err != nil {
		return ""
	}
	var b strings.Builder
	b.Grow(96)
	b.WriteString(strconv.FormatInt(st.ModTime().UnixNano(), 36))
	if class == model.ClassVCS {
		// Include git pack/index/head mtimes so commits or gc invalidate .git size.
		if gs := gitx.QuickStamp(projectDir); gs != "" {
			b.WriteByte('|')
			b.WriteString(gs)
		}
		if packSt, perr := os.Stat(filepath.Join(path, "objects", "pack")); perr == nil {
			b.WriteString("|pk=")
			b.WriteString(strconv.FormatInt(packSt.ModTime().UnixNano(), 36))
		}
		return b.String()
	}
	// Check immediate child count and max mtime (1 single unsorted ReadDir, O(immediate children)).
	if entries, rerr := readDirUnsorted(path); rerr == nil {
		var maxMtime int64
		for _, e := range entries {
			if info, ierr := e.Info(); ierr == nil {
				if ns := info.ModTime().UnixNano(); ns > maxMtime {
					maxMtime = ns
				}
			}
		}
		b.WriteByte(':')
		b.WriteString(strconv.Itoa(len(entries)))
		b.WriteByte(':')
		b.WriteString(strconv.FormatInt(maxMtime, 36))
	}
	return b.String()
}

// parseCachedDirSize checks whether an entry "stamp=size" matches stamp and
// returns the cached size if so.
func parseCachedDirSize(entry, stamp string) (int64, bool) {
	if stamp == "" || entry == "" {
		return 0, false
	}
	prefix := stamp + "="
	if !strings.HasPrefix(entry, prefix) {
		return 0, false
	}
	n, err := strconv.ParseInt(entry[len(prefix):], 10, 64)
	if err != nil || n < 0 {
		return 0, false
	}
	return n, true
}

// Measure measures the project at dir: how much of it is code, how much of
// it is dependencies, which languages it is written in and which
// technologies it uses.
func Measure(dir string, opts model.ScanOptions) model.Project {
	return MeasureWithCache(dir, opts, nil, nil)
}

// MeasureWithCache measures the project at dir while optionally reusing
// unchanged special-directory sizes from cached (unless opts.Force is true)
// and deduplicating shared Go module cache lookups via goMemo.
func MeasureWithCache(dir string, opts model.ScanOptions, cached *model.Project, goMemo *sync.Map) model.Project {
	p := model.Project{Path: dir}
	groups := map[string]*model.DepGroup{}
	languages := map[string]*model.Language{}
	dirStamps := map[string]string{}

	var cachedStamps map[string]string
	if !opts.Force && cached != nil && len(cached.DirStamps) > 0 {
		cachedStamps = cached.DirStamps
	}

	var rootEntries []os.DirEntry
	stack := []string{dir}
	for len(stack) > 0 {
		cur := stack[len(stack)-1]
		stack = stack[:len(stack)-1]

		entries, err := readDirUnsorted(cur)
		if err != nil {
			continue
		}
		if cur == dir {
			rootEntries = entries
		}

		for _, d := range entries {
			name := d.Name()
			path := filepath.Join(cur, name)
			if d.IsDir() {
				// A directory that is one of the known ones is measured as a
				// whole (or reused from incremental cache), and put in the
				// class it belongs to.
				if class, ok := specialDirs[name]; ok {
					stamp := specialDirStamp(path, class.Class, dir)
					size, hit := parseCachedDirSize(cachedStamps[path], stamp)
					if !hit {
						size = MeasureDirSize(path)
					}
					if stamp != "" {
						dirStamps[path] = stamp + "=" + strconv.FormatInt(size, 10)
					}
					switch class.Class {
					case model.ClassVCS:
						p.VCSSize += size
					case model.ClassDeps:
						p.DepSize += size
					case model.ClassBuild:
						p.BuildSize += size
					case model.ClassIDE:
						p.IDESize += size
					case model.ClassCache:
						p.CacheSize += size
					}
					key := class.Class + "/" + class.Tool
					if group, ok := groups[key]; ok {
						group.Size += size
						group.Count++
					} else {
						groups[key] = &model.DepGroup{
							Class: class.Class,
							Tool:  class.Tool,
							Size:  size,
							Count: 1,
							Path:  path,
						}
					}
					continue
				}
				stack = append(stack, path)
				continue
			}

			info, err := d.Info()
			if err != nil {
				continue
			}
			size := info.Size()
			p.SourceSize += size
			p.FileCount++
			if info.ModTime().After(p.LastFile) {
				p.LastFile = info.ModTime()
			}
			if format := AIModelFormat(name, size); format != "" {
				p.AIModels = append(p.AIModels, model.AIModel{
					Name:   name,
					Path:   path,
					Size:   size,
					Format: format,
				})
				p.AIModelSize += size
			}
			if size > maxLanguageFileSize {
				continue
			}
			lang, ok := LanguageOf(name)
			if !ok {
				continue
			}
			l := languages[lang]
			if l == nil {
				l = &model.Language{Name: lang, Color: enry.GetColor(lang)}
				languages[lang] = l
			}
			l.Files++
			l.Size += size
		}
	}

	if len(dirStamps) > 0 {
		p.DirStamps = dirStamps
	}

	list := make([]model.Language, 0, len(languages))
	for _, l := range languages {
		list = append(list, *l)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Size > list[j].Size })
	if len(list) > 10 {
		list = list[:10]
	}
	p.Languages = list
	for _, l := range list {
		if !markupLanguages[l.Name] {
			p.PrimaryLang = l.Name
			break
		}
	}

	// The name of the project is the name of its repository, or the name of
	// its folder when it has no git configuration.
	git := gitx.ReadInfo(dir)
	p.HasGit = git.HasGit
	p.Remote = git.Remote
	p.RemoteWeb = git.RemoteWeb
	p.Host = git.Host
	p.Owner = git.Owner
	p.Branch = git.Branch
	p.IsWorktree = git.IsWorktree
	p.WorktreeMain = git.WorktreeMain
	p.GitEmail = git.Email
	if git.HasGit {
		p.GitStamp = gitx.QuickStamp(dir)
	}
	p.Name = filepath.Base(dir)
	p.NameSource = "folder"
	if git.Repo != "" {
		p.Name = git.Repo
		p.NameSource = "git"
	}

	stackInfo := DetectStack(dir)
	p.Ecosystem = stackInfo.Ecosystem
	p.Stack = stackInfo.Stack
	p.Manifests = stackInfo.Manifests
	p.Dependencies = stackInfo.Dependencies
	p.EnvFiles = findEnvFilesFromEntries(rootEntries)

	// A project that holds the weights of a model says so in its stack.
	if len(p.AIModels) > 0 {
		p.Stack = append(p.Stack, "AI 模型")
		p.Stack = append(p.Stack, AIModelFormatsIn(p.AIModels)...)
	}
	p.Stack = model.Dedupe(p.Stack)

	// Only peek the first 4 KB of README during scan to extract its title;
	// the full README body is loaded lazily when the user opens the README tab.
	p.ReadmeName, p.ReadmeTitle = ReadReadmeHeaderFromEntries(dir, rootEntries)

	if info, err := os.Stat(dir); err == nil {
		p.Modified = info.ModTime()
	}

	p.TotalSize = p.SourceSize + p.DepSize + p.BuildSize + p.VCSSize + p.IDESize + p.CacheSize
	p.DepGroups = sortGroups(groups)

	if opts.IncludeGoCache {
		p.GoCacheSize = GoModuleCacheSizeCached(dir, goMemo)
	}
	return p
}

var readmeCandidates = []string{
	"README.md", "readme.md", "Readme.md", "README.MD", "README.markdown",
	"README.rst", "README.txt", "README", "README.html",
}

// ReadReadmeHeaderFromEntries finds the README using already-read root entries
// and reads at most 4 KB to extract its first heading.
func ReadReadmeHeaderFromEntries(dir string, entries []os.DirEntry) (name, title string) {
	if len(entries) == 0 {
		return ReadReadmeHeader(dir)
	}
	files := make(map[string]bool, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			files[e.Name()] = true
		}
	}
	for _, n := range readmeCandidates {
		if files[n] {
			return n, readReadmeTitlePeek(filepath.Join(dir, n))
		}
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lower := strings.ToLower(e.Name())
		if !strings.HasPrefix(lower, "readme") {
			continue
		}
		switch filepath.Ext(lower) {
		case ".md", ".markdown", ".rst", ".txt":
			return e.Name(), readReadmeTitlePeek(filepath.Join(dir, e.Name()))
		}
	}
	return "", ""
}

// ReadReadmeHeader extracts the README filename and first heading by peeking
// at most 4 KB of the file.
func ReadReadmeHeader(dir string) (name, title string) {
	entries, err := readDirUnsorted(dir)
	if err != nil {
		return "", ""
	}
	return ReadReadmeHeaderFromEntries(dir, entries)
}

func readReadmeTitlePeek(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer func() { _ = f.Close() }()
	buf := make([]byte, maxReadmeHeaderSize)
	n, _ := io.ReadFull(f, buf)
	if n == 0 {
		return ""
	}
	return readmeTitle(trimValidUTF8(buf[:n]))
}

// ReadReadme reads the README of the project at dir when requested on demand.
func ReadReadme(dir string) (name, content, title string) {
	for _, n := range readmeCandidates {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		return n, trimBytes(data), readmeTitle(string(data))
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", "", ""
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		lower := strings.ToLower(e.Name())
		if !strings.HasPrefix(lower, "readme") {
			continue
		}
		switch filepath.Ext(lower) {
		case ".md", ".markdown", ".rst", ".txt":
			data, err := os.ReadFile(filepath.Join(dir, e.Name()))
			if err != nil {
				continue
			}
			return e.Name(), trimBytes(data), readmeTitle(string(data))
		}
	}
	return "", "", ""
}

// readmeTitle takes the first heading of a README.
func readmeTitle(text string) string {
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return ""
}

// trimBytes keeps a file within the size the app reads and guarantees valid UTF-8.
func trimBytes(data []byte) string {
	if len(data) > maxReadmeSize {
		data = data[:maxReadmeSize]
	}
	return trimValidUTF8(data)
}

// trimValidUTF8 strips any partial multi-byte UTF-8 sequence at the end of a
// truncated slice and replaces remaining invalid bytes so JSON v2 never rejects it.
func trimValidUTF8(data []byte) string {
	for len(data) > 0 && !utf8.Valid(data) {
		r, size := utf8.DecodeLastRune(data)
		if r == utf8.RuneError && size == 1 {
			data = data[:len(data)-1]
			continue
		}
		break
	}
	return model.CleanUTF8(string(data))
}

// GoModuleCacheSize measures how much of the shared Go module cache the
// dependencies of the project at dir take.
func GoModuleCacheSize(dir string) int64 {
	return GoModuleCacheSizeCached(dir, nil)
}

// GoModuleCacheSizeCached measures Go module cache usage while optionally
// memoizing per-module @v zip sizes in memo across multiple projects in a scan.
func GoModuleCacheSizeCached(dir string, memo *sync.Map) int64 {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return 0
	}
	root := ModuleCacheRoot()
	if root == "" {
		return 0
	}
	var total int64
	for _, m := range goModPaths(data) {
		if memo != nil {
			if cached, ok := memo.Load(m); ok {
				total += cached.(int64)
				continue
			}
		}
		var modTotal int64
		modDir := filepath.Join(root, "cache", "download", filepath.FromSlash(escapeModulePath(m)), "@v")
		entries, err := readDirUnsorted(modDir)
		if err == nil {
			for _, e := range entries {
				if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
					continue
				}
				if info, err := e.Info(); err == nil {
					modTotal += info.Size()
				}
			}
		}
		if memo != nil {
			memo.Store(m, modTotal)
		}
		total += modTotal
	}
	return total
}

// goModPaths reads the module paths a go.mod requires.
func goModPaths(data []byte) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "replace") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[1], "v") {
			continue
		}
		path := fields[0]
		if !strings.Contains(path, ".") || seen[path] {
			continue
		}
		seen[path] = true
		out = append(out, path)
	}
	return out
}

// escapeModulePath turns a module path into the path it has in the module
// cache, where every capital letter becomes an exclamation mark and a
// lower-case letter.
func escapeModulePath(path string) string {
	var b strings.Builder
	for _, r := range path {
		if r >= 'A' && r <= 'Z' {
			b.WriteByte('!')
			b.WriteRune(r + ('a' - 'A'))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ModuleCacheRoot is the directory the Go tool keeps its modules in.
func ModuleCacheRoot() string {
	if dir := os.Getenv("GOMODCACHE"); dir != "" {
		return dir
	}
	if dir := os.Getenv("GOPATH"); dir != "" {
		return filepath.Join(dir, "pkg", "mod")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, "go", "pkg", "mod")
}

// sortGroups turns the groups of special directories into a list, the
// biggest first.
func sortGroups(groups map[string]*model.DepGroup) []model.DepGroup {
	out := make([]model.DepGroup, 0, len(groups))
	for _, group := range groups {
		out = append(out, *group)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Size != out[j].Size {
			return out[i].Size > out[j].Size
		}
		return out[i].Class < out[j].Class
	})
	return out
}

// findEnvFiles lists local environment files in the project root (such as .env
// or .env.local), skipping template/example files that do not hold secrets.
func findEnvFiles(dir string) []string {
	entries, err := readDirUnsorted(dir)
	if err != nil {
		return nil
	}
	return findEnvFilesFromEntries(entries)
}

func findEnvFilesFromEntries(entries []os.DirEntry) []string {
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		lower := strings.ToLower(name)
		if lower != ".env" && !strings.HasPrefix(lower, ".env.") {
			continue
		}
		if strings.HasSuffix(lower, ".example") ||
			strings.HasSuffix(lower, ".sample") ||
			strings.HasSuffix(lower, ".template") ||
			strings.HasSuffix(lower, ".dist") ||
			strings.HasSuffix(lower, ".defaults") ||
			strings.HasSuffix(lower, ".schema") {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}
