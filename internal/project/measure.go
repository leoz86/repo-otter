// Package project finds the projects under a directory, measures them, and
// tells which technologies they are built with. Everything is read from the
// files on disk; nothing is sent anywhere.
package project

import (
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/go-enry/go-enry/v2"

	"github.com/qiawen/repo-otter/internal/gitx"
	"github.com/qiawen/repo-otter/internal/model"
)

// maxLanguageFileSize is the size a file may have before it is counted for
// the languages of a project, so that a large binary does not drown the
// language it happens to have the extension of.
const maxLanguageFileSize = 2 << 20

// maxReadmeSize is how much of a README the app reads.
const maxReadmeSize = 512 << 10

// MeasureDirSize adds up the size of every file under dir.
func MeasureDirSize(dir string) int64 {
	var total int64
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
		total += info.Size()
		return nil
	})
	return total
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

// Measure measures the project at dir: how much of it is code, how much of
// it is dependencies, which languages it is written in and which
// technologies it uses.
func Measure(dir string, opts model.ScanOptions) model.Project {
	p := model.Project{Path: dir}
	groups := map[string]*model.DepGroup{}
	languages := map[string]*model.Language{}

	_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			if d != nil && d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		name := d.Name()
		if d.IsDir() {
			if path == dir {
				return nil
			}
			// A directory that is one of the known ones is measured as a
			// whole, and put in the class it belongs to.
			if class, ok := specialDirs[name]; ok {
				size := MeasureDirSize(path)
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
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return nil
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
			return nil
		}
		lang, ok := LanguageOf(name)
		if !ok {
			return nil
		}
		l := languages[lang]
		if l == nil {
			l = &model.Language{Name: lang, Color: enry.GetColor(lang)}
			languages[lang] = l
		}
		l.Files++
		l.Size += size
		return nil
	})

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
	p.Name = filepath.Base(dir)
	p.NameSource = "folder"
	if git.Repo != "" {
		p.Name = git.Repo
		p.NameSource = "git"
	}

	stack := DetectStack(dir)
	p.Ecosystem = stack.Ecosystem
	p.Stack = stack.Stack
	p.Manifests = stack.Manifests
	p.Dependencies = stack.Dependencies
	p.EnvFiles = findEnvFiles(dir)

	// A project that holds the weights of a model says so in its stack.
	if len(p.AIModels) > 0 {
		p.Stack = append(p.Stack, "AI 模型")
		p.Stack = append(p.Stack, AIModelFormatsIn(p.AIModels)...)
	}
	p.Stack = model.Dedupe(p.Stack)

	p.ReadmeName, p.Readme, p.ReadmeTitle = ReadReadme(dir)

	if info, err := os.Stat(dir); err == nil {
		p.Modified = info.ModTime()
	}

	p.TotalSize = p.SourceSize + p.DepSize + p.BuildSize + p.VCSSize + p.IDESize + p.CacheSize
	p.DepGroups = sortGroups(groups)

	if opts.IncludeGoCache {
		p.GoCacheSize = GoModuleCacheSize(dir)
	}
	return p
}

// ReadReadme reads the README of the project at dir.
func ReadReadme(dir string) (name, content, title string) {
	candidates := []string{
		"README.md", "readme.md", "Readme.md", "README.MD", "README.markdown",
		"README.rst", "README.txt", "README", "README.html",
	}
	for _, n := range candidates {
		data, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			continue
		}
		return n, trimBytes(data), readmeTitle(string(data))
	}
	// Any other file that starts with README and ends with an extension the
	// app can show.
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

// trimBytes keeps a file within the size the app reads.
func trimBytes(data []byte) string {
	if len(data) > maxReadmeSize {
		data = data[:maxReadmeSize]
	}
	return string(data)
}

// GoModuleCacheSize measures how much of the shared Go module cache the
// dependencies of the project at dir take.
func GoModuleCacheSize(dir string) int64 {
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
		dir := filepath.Join(root, "cache", "download", filepath.FromSlash(escapeModulePath(m)), "@v")
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".zip") {
				continue
			}
			if info, err := e.Info(); err == nil {
				total += info.Size()
			}
		}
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
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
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
