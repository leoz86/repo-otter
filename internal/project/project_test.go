package project

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/qiawen/repo-otter/internal/model"
)

// write makes a file, with the folders it is in.
func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestFindFindsProjects(t *testing.T) {
	root := t.TempDir()

	// A Node project with dependencies.
	write(t, filepath.Join(root, "web", "package.json"), `{
	  "name": "web",
	  "dependencies": {"react": "^19.0.0", "next": "^15.0.0"},
	  "devDependencies": {"typescript": "^5.0.0", "vite": "^8.0.0"}
	}`)
	write(t, filepath.Join(root, "web", "src", "main.ts"), "console.log(1)\n")
	write(t, filepath.Join(root, "web", "README.md"), "# Web App\n\nThe web frontend.\n")
	write(t, filepath.Join(root, "web", "node_modules", "react", "index.js"), strings.Repeat("x", 2048))

	// A Go project with a git directory.
	write(t, filepath.Join(root, "api", "go.mod"), "module example.com/api\n\ngo 1.27.4\n\nrequire github.com/gin-gonic/gin v1.9.1\n")
	write(t, filepath.Join(root, "api", "main.go"), "package main\n\nfunc main() {}\n")
	write(t, filepath.Join(root, "api", ".git", "config"), "[remote \"origin\"]\n\turl = git@github.com:acme/api.git\n")
	write(t, filepath.Join(root, "api", ".git", "HEAD"), "ref: refs/heads/main\n")

	// A directory that is not a project.
	write(t, filepath.Join(root, "notes", "todo.txt"), "hello\n")

	dirs, _ := Find(root, 3, false, nil)
	if len(dirs) != 2 {
		t.Fatalf("found %v, want 2 projects", dirs)
	}

	projects := map[string]model.Project{}
	for _, dir := range dirs {
		projects[filepath.Base(dir)] = Measure(dir, model.ScanOptions{MaxDepth: 3})
	}

	web := projects["web"]
	if web.Ecosystem != "Node.js" {
		t.Errorf("web ecosystem = %q, want Node.js", web.Ecosystem)
	}
	if web.PrimaryLang != "TypeScript" {
		t.Errorf("web primary language = %q, want TypeScript", web.PrimaryLang)
	}
	if len(web.Stack) == 0 {
		t.Error("web stack is empty")
	}
	if web.SourceSize == 0 {
		t.Error("web source size is 0")
	}
	if web.DepSize != 2048 {
		t.Errorf("web dependency size = %d, want 2048", web.DepSize)
	}
	if web.ReadmeTitle != "Web App" {
		t.Errorf("web readme title = %q, want Web App", web.ReadmeTitle)
	}
	if web.TotalSize != web.SourceSize+web.DepSize+web.BuildSize+web.VCSSize {
		t.Error("web total size does not add up")
	}

	api := projects["api"]
	if !api.HasGit {
		t.Error("api has no git")
	}
	if api.Name != "api" {
		t.Errorf("api name = %q, want api", api.Name)
	}
	if api.Host != "github.com" || api.Owner != "acme" {
		t.Errorf("api remote = %q %q, want github.com acme", api.Host, api.Owner)
	}
	if api.Branch != "main" {
		t.Errorf("api branch = %q, want main", api.Branch)
	}
	if api.Ecosystem != "Go" {
		t.Errorf("api ecosystem = %q, want Go", api.Ecosystem)
	}
	if api.VCSSize == 0 {
		t.Error("api git size is 0")
	}
}

func TestEscapeModulePath(t *testing.T) {
	if got := escapeModulePath("github.com/Masterminds/semver"); got != "github.com/!masterminds/semver" {
		t.Errorf("escapeModulePath = %q", got)
	}
}

// TestScanRealDirectory scans a real directory of projects, when the
// environment names one. It is how the scanner is checked against the
// projects the user actually keeps.
func TestScanRealDirectory(t *testing.T) {
	root := os.Getenv("SCAN_TEST_DIR")
	if root == "" {
		t.Skip("set SCAN_TEST_DIR to scan a real directory")
	}
	dirs, _ := Find(root, 4, false, nil)
	if len(dirs) == 0 {
		t.Fatal("found no projects")
	}
	start := time.Now()
	for _, dir := range dirs {
		p := Measure(dir, model.ScanOptions{MaxDepth: 4, IncludeGoCache: true})
		t.Logf("%-28s %-10s %-8s src=%-10s dep=%-10s git=%-5v stack=%v",
			p.Name, p.Ecosystem, p.PrimaryLang,
			formatSize(p.SourceSize), formatSize(p.DepSize), p.HasGit, p.Stack)
	}
	t.Logf("%d projects in %s", len(dirs), time.Since(start))
}

func formatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGT"[exp])
}

func TestDetectAIModels(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "models", "qwen2.5-7b-q4.gguf"), strings.Repeat("a", 1024))
	write(t, filepath.Join(root, "model.safetensors"), strings.Repeat("b", 2048))
	write(t, filepath.Join(root, "weights.bin"), strings.Repeat("c", 100))
	write(t, filepath.Join(root, "main.go"), "package main\n")

	p := Measure(root, model.ScanOptions{MaxDepth: 3})
	if len(p.AIModels) != 2 {
		t.Fatalf("found %d model files, want 2: %v", len(p.AIModels), p.AIModels)
	}
	formats := map[string]bool{}
	for _, item := range p.AIModels {
		formats[item.Format] = true
	}
	if !formats["GGUF"] || !formats["Safetensors"] {
		t.Errorf("formats = %v, want GGUF and Safetensors", formats)
	}
	if p.AIModelSize != 1024+2048 {
		t.Errorf("model size = %d, want %d", p.AIModelSize, 1024+2048)
	}
	var hasAI bool
	for _, item := range p.Stack {
		if item == "AI 模型" {
			hasAI = true
		}
	}
	if !hasAI {
		t.Errorf("stack %v does not mention AI 模型", p.Stack)
	}
}

func TestClassifySpecialDirs(t *testing.T) {
	cases := map[string]model.DirClass{
		".git":         {Class: model.ClassVCS, Tool: "git"},
		".svn":         {Class: model.ClassVCS, Tool: "subversion"},
		".idea":        {Class: model.ClassIDE, Tool: "jetbrains"},
		".vscode":      {Class: model.ClassIDE, Tool: "vscode"},
		"node_modules": {Class: model.ClassDeps, Tool: "node"},
		"vendor":       {Class: model.ClassDeps, Tool: "go"},
		"target":       {Class: model.ClassBuild, Tool: "rust"},
		"dist":         {Class: model.ClassBuild, Tool: "web"},
		"__pycache__":  {Class: model.ClassCache, Tool: "python"},
		".terraform":   {Class: model.ClassCache, Tool: "terraform"},
		"src":          {Class: model.ClassSource, Tool: ""},
		"some-package": {Class: model.ClassSource, Tool: ""},
	}
	for name, want := range cases {
		if got := ClassifyDir(name); got != want {
			t.Errorf("ClassifyDir(%q) = %+v, want %+v", name, got, want)
		}
	}
}

func TestMeasureClassifiesSpecialDirs(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "main.go"), strings.Repeat("a", 1000))
	write(t, filepath.Join(root, "node_modules", "left-pad", "index.js"), strings.Repeat("b", 2000))
	write(t, filepath.Join(root, ".git", "HEAD"), strings.Repeat("c", 300))
	write(t, filepath.Join(root, ".idea", "workspace.xml"), strings.Repeat("d", 400))
	write(t, filepath.Join(root, "__pycache__", "x.pyc"), strings.Repeat("e", 500))

	p := Measure(root, model.ScanOptions{MaxDepth: 3})
	if p.SourceSize != 1000 {
		t.Errorf("source = %d, want 1000", p.SourceSize)
	}
	if p.DepSize != 2000 {
		t.Errorf("dependencies = %d, want 2000", p.DepSize)
	}
	if p.VCSSize != 300 {
		t.Errorf("vcs = %d, want 300", p.VCSSize)
	}
	if p.IDESize != 400 {
		t.Errorf("ide = %d, want 400", p.IDESize)
	}
	if p.CacheSize != 500 {
		t.Errorf("cache = %d, want 500", p.CacheSize)
	}
	if p.TotalSize != 4200 {
		t.Errorf("total = %d, want 4200", p.TotalSize)
	}
	// The groups say what each special directory is and whose it is.
	groups := map[string]model.DepGroup{}
	for _, group := range p.DepGroups {
		groups[group.Class+"/"+group.Tool] = group
	}
	for _, want := range []struct{ class, tool string }{
		{model.ClassDeps, "node"},
		{model.ClassVCS, "git"},
		{model.ClassIDE, "jetbrains"},
		{model.ClassCache, "python"},
	} {
		if _, ok := groups[want.class+"/"+want.tool]; !ok {
			t.Errorf("no group %s/%s in %v", want.class, want.tool, p.DepGroups)
		}
	}
}

func TestMeasurePlainDirCountsTheFiles(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "a.txt"), "hello")
	write(t, filepath.Join(dir, "b", "c.txt"), "world")

	size, files := MeasurePlainDir(dir)
	if size != 10 {
		t.Errorf("size = %d, want 10", size)
	}
	if files != 2 {
		t.Errorf("files = %d, want 2", files)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatal(err)
	}
}

func TestMeasureSanitizesNonUTF8ManifestsAndReadme(t *testing.T) {
	dir := t.TempDir()
	// UTF-16LE requirements.txt (common from PowerShell pip freeze > requirements.txt)
	utf16Req := []byte{0xFF, 0xFE}
	for _, r := range "fastapi==0.115.0\r\nrequests==2.32.0\r\n" {
		utf16Req = append(utf16Req, byte(r), 0x00)
	}
	if err := os.WriteFile(filepath.Join(dir, "requirements.txt"), utf16Req, 0o644); err != nil {
		t.Fatal(err)
	}
	// pom.xml with invalid GBK / non-UTF-8 bytes inside artifactId
	badPom := append([]byte("<project><artifactId>demo-"), 0x80, 0xFE)
	badPom = append(badPom, []byte("-lib</artifactId></project>")...)
	if err := os.WriteFile(filepath.Join(dir, "pom.xml"), badPom, 0o644); err != nil {
		t.Fatal(err)
	}
	// README with invalid UTF-8 bytes in title
	badReadme := append([]byte("# Title "), 0xC0, 0xAF, '\n')
	if err := os.WriteFile(filepath.Join(dir, "README.md"), badReadme, 0o644); err != nil {
		t.Fatal(err)
	}

	p := Measure(dir, model.ScanOptions{MaxDepth: 2})
	p.SanitizeUTF8()

	foundFastAPI := false
	for _, dep := range p.Dependencies {
		if !utf8.ValidString(dep) {
			t.Fatalf("dependency %q contains invalid UTF-8", dep)
		}
		if dep == "fastapi" {
			foundFastAPI = true
		}
	}
	if !foundFastAPI {
		t.Errorf("expected UTF-16LE requirements.txt to decode fastapi, got %v", p.Dependencies)
	}
	if !utf8.ValidString(p.ReadmeTitle) {
		t.Fatalf("ReadmeTitle %q contains invalid UTF-8", p.ReadmeTitle)
	}
}
