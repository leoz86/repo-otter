package project

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/qiawen/repo-otter/internal/model"
)

// decodeManifestText turns raw manifest bytes into valid UTF-8 text,
// gracefully decoding UTF-16LE/BE (e.g., PowerShell pip freeze output),
// stripping UTF-8 BOM, and removing invalid byte sequences (e.g., GBK comments).
func decodeManifestText(data []byte) string {
	if len(data) >= 2 && data[0] == 0xFF && data[1] == 0xFE {
		return decodeUTF16(data[2:], binary.LittleEndian)
	}
	if len(data) >= 2 && data[0] == 0xFE && data[1] == 0xFF {
		return decodeUTF16(data[2:], binary.BigEndian)
	}
	if len(data) >= 3 && data[0] == 0xEF && data[1] == 0xBB && data[2] == 0xBF {
		data = data[3:]
	}
	s := string(data)
	if !utf8.ValidString(s) {
		s = strings.ToValidUTF8(s, "")
	}
	return s
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	n := len(b) / 2
	u16 := make([]uint16, n)
	for i := range n {
		u16[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(u16))
}

// projectMarkers are the files and directories that make a directory a
// project. A directory with one of them is a project root.
var projectMarkers = []string{
	".git",
	"package.json",
	"go.mod",
	"Cargo.toml",
	"pyproject.toml",
	"requirements.txt",
	"setup.py",
	"Pipfile",
	"composer.json",
	"Gemfile",
	"pom.xml",
	"build.gradle",
	"build.gradle.kts",
	"settings.gradle",
	"mix.exs",
	"pubspec.yaml",
	"Package.swift",
	"CMakeLists.txt",
	"Makefile",
	"Dockerfile",
	"docker-compose.yml",
	"docker-compose.yaml",
	"deno.json",
	"build.sbt",
}

// projectGlobs are the markers that end in a pattern.
var projectGlobs = []string{"*.csproj", "*.sln", "*.fsproj", "*.vbproj", "*.xcodeproj"}

// skipDirs are the directories the scanner does not walk into, and never
// mistakes for a project.
var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "dist": true, "build": true,
	"out": true, "target": true, ".next": true, ".nuxt": true, ".output": true,
	".svelte-kit": true, ".parcel-cache": true, ".turbo": true, ".cache": true,
	"coverage": true, ".gradle": true, ".idea": true, ".vscode": true,
	"__pycache__": true, ".pytest_cache": true, ".mypy_cache": true, ".ruff_cache": true,
	".venv": true, "venv": true, "env": true, "site-packages": true,
	"Pods": true, "DerivedData": true, "bower_components": true,
	".terraform": true, ".dart_tool": true, ".pub-cache": true,
	".bundle": true, ".yarn": true, ".pnpm-store": true, ".cargo": true,
	".svn": true, ".hg": true, "CVS": true, "bin": true, "obj": true,
	".mygo": true, ".agents": true, ".expo": true, ".serverless": true,
}

// projectMarkerSet is the O(1) lookup form of projectMarkers.
var projectMarkerSet = func() map[string]bool {
	m := make(map[string]bool, len(projectMarkers))
	for _, k := range projectMarkers {
		m[k] = true
	}
	return m
}()

// projectSuffixes are the extension markers checked without filepath.Match.
var projectSuffixes = []string{".csproj", ".sln", ".fsproj", ".vbproj", ".xcodeproj"}

// hasProjectMarker reports whether entries contain any marker that identifies
// the directory as a project root.
func hasProjectMarker(entries []os.DirEntry) bool {
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if name == ".git" || strings.HasSuffix(name, ".xcodeproj") {
				return true
			}
			continue
		}
		if projectMarkerSet[name] {
			return true
		}
		for _, suf := range projectSuffixes {
			if strings.HasSuffix(name, suf) {
				return true
			}
		}
	}
	return false
}

// isProjectDir reports whether the directory is a project root, and the
// markers that made it one.
func isProjectDir(dir string) (bool, []string) {
	entries, err := readDirUnsorted(dir)
	if err != nil {
		return false, nil
	}
	var found []string
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() {
			if name == ".git" || strings.HasSuffix(name, ".xcodeproj") {
				found = append(found, name)
			}
			continue
		}
		if projectMarkerSet[name] {
			found = append(found, name)
			continue
		}
		if len(found) > 0 {
			continue
		}
		for _, suf := range projectSuffixes {
			if strings.HasSuffix(name, suf) {
				found = append(found, name)
				break
			}
		}
	}
	return len(found) > 0, found
}

// StackInfo is the tech stack the scanner reads from a project's manifests.
// detectStack reads the manifests of the project at dir and tells which
// technologies it is built with. Everything is read from the files on disk,
// nothing is sent anywhere.
func DetectStack(dir string) model.StackInfo {
	info := model.StackInfo{}
	seen := map[string]bool{}
	seenDeps := map[string]bool{}
	add := func(items ...string) {
		for _, it := range items {
			if it == "" || seen[it] {
				continue
			}
			seen[it] = true
			info.Stack = append(info.Stack, it)
		}
	}
	addDeps := func(items ...string) {
		for _, it := range items {
			it = strings.TrimSpace(it)
			if it == "" || seenDeps[it] || len(info.Dependencies) >= 250 {
				continue
			}
			seenDeps[it] = true
			info.Dependencies = append(info.Dependencies, it)
		}
	}
	mark := func(name string) {
		for _, m := range info.Manifests {
			if m == name {
				return
			}
		}
		info.Manifests = append(info.Manifests, name)
	}

	ecosystems := map[string]int{}

	if data, err := os.ReadFile(filepath.Join(dir, "package.json")); err == nil {
		mark("package.json")
		libs, raw := parsePackageJSON(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Node.js"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "go.mod")); err == nil {
		mark("go.mod")
		libs, raw := parseGoMod(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Go"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "requirements.txt")); err == nil {
		mark("requirements.txt")
		libs, raw := parseRequirements(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Python"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "pyproject.toml")); err == nil {
		mark("pyproject.toml")
		libs, raw := parsePyproject(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Python"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "Cargo.toml")); err == nil {
		mark("Cargo.toml")
		libs, raw := parseCargoToml(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Rust"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "pom.xml")); err == nil {
		mark("pom.xml")
		libs, raw := parsePomXML(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Java"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "build.gradle")); err == nil {
		mark("build.gradle")
		libs, raw := parseGradle(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Java"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "build.gradle.kts")); err == nil {
		mark("build.gradle.kts")
		libs, raw := parseGradle(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Kotlin"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "Gemfile")); err == nil {
		mark("Gemfile")
		libs, raw := parseGemfile(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["Ruby"] += len(libs)
	}
	if data, err := os.ReadFile(filepath.Join(dir, "composer.json")); err == nil {
		mark("composer.json")
		libs, raw := parseComposerJSON(data)
		add(libs...)
		addDeps(raw...)
		ecosystems["PHP"] += len(libs)
	}
	if libs, raw, name := parseDotNet(dir); name != "" {
		mark(name)
		add(libs...)
		addDeps(raw...)
		ecosystems[".NET"] += len(libs)
	}

	sort.Strings(info.Dependencies)

	// The build and the infrastructure around the project.
	add(infraStack(dir)...)

	if len(ecosystems) > 0 {
		best, score := "", -1
		for name, n := range ecosystems {
			if n > score || (n == score && name < best) {
				best, score = name, n
			}
		}
		info.Ecosystem = best
	}
	return info
}

// infraStack tells the tools a project is built and shipped with.
func infraStack(dir string) []string {
	var out []string
	exists := func(name string) bool {
		_, err := os.Stat(filepath.Join(dir, name))
		return err == nil
	}
	if exists("Dockerfile") {
		out = append(out, "Docker")
	}
	if exists("docker-compose.yml") || exists("docker-compose.yaml") {
		out = append(out, "Docker Compose")
	}
	if exists(".github/workflows") {
		if entries, err := os.ReadDir(filepath.Join(dir, ".github", "workflows")); err == nil {
			for _, e := range entries {
				if !e.IsDir() && strings.HasSuffix(e.Name(), ".yml") {
					out = append(out, "GitHub Actions")
					break
				}
			}
		}
	}
	if exists(".gitlab-ci.yml") {
		out = append(out, "GitLab CI")
	}
	if exists("Jenkinsfile") {
		out = append(out, "Jenkins")
	}
	if exists("Makefile") {
		out = append(out, "Make")
	}
	if exists("CMakeLists.txt") {
		out = append(out, "CMake")
	}
	if entries, err := os.ReadDir(dir); err == nil {
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if strings.HasSuffix(name, ".tf") {
				out = append(out, "Terraform")
			}
			if strings.HasSuffix(name, ".yaml") || strings.HasSuffix(name, ".yml") {
				if data, err := os.ReadFile(filepath.Join(dir, name)); err == nil {
					if strings.Contains(string(data), "kind: Deployment") ||
						strings.Contains(string(data), "kind: Service") {
						out = append(out, "Kubernetes")
					}
				}
			}
		}
	}
	return out
}

// parsePackageJSON reads the dependencies of a package.json.
func parsePackageJSON(data []byte) ([]string, []string) {
	var pkg struct {
		Dependencies     map[string]string `json:"dependencies"`
		DevDependencies  map[string]string `json:"devDependencies"`
		PeerDependencies map[string]string `json:"peerDependencies"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, nil
	}
	names := make([]string, 0, len(pkg.Dependencies)+len(pkg.DevDependencies)+len(pkg.PeerDependencies))
	for _, group := range []map[string]string{pkg.Dependencies, pkg.DevDependencies, pkg.PeerDependencies} {
		for name := range group {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	var out []string
	for _, name := range names {
		if label, ok := nodeLibraries[name]; ok {
			out = append(out, label)
		}
	}
	return out, names
}

// parseGoMod reads the requirements of a go.mod.
func parseGoMod(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	for _, line := range strings.Split(decodeManifestText(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "//") || strings.HasPrefix(line, "replace") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.HasPrefix(fields[1], "v") {
			continue
		}
		path := fields[0]
		if !strings.Contains(path, ".") || strings.Contains(path, "=>") {
			continue
		}
		// Keep direct dependencies in raw list (skip "// indirect" noise).
		if !strings.Contains(line, "// indirect") {
			raw = append(raw, path)
		}
		if label, ok := goLibraries[path]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

// parseRequirements reads the packages of a requirements.txt.
func parseRequirements(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	for _, line := range strings.Split(decodeManifestText(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		name := fields[0]
		for _, sep := range []string{"[", "==", ">=", "<=", "~=", "!=", ">", "<", ";"} {
			if i := strings.Index(name, sep); i >= 0 {
				name = name[:i]
			}
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		raw = append(raw, name)
		if label, ok := pythonLibraries[strings.ToLower(name)]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

var (
	pyprojectDeps = regexp.MustCompile(`(?s)dependencies\s*=\s*\[(.*?)\]`)
	pyprojectItem = regexp.MustCompile(`["']([A-Za-z0-9_.\-]+)`)
	poetryDep     = regexp.MustCompile(`(?m)^\s*([A-Za-z0-9_.\-]+)\s*=\s*["\^~><=0-9]`)
)

// parsePyproject reads the dependencies of a pyproject.toml.
func parsePyproject(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	text := decodeManifestText(data)
	for _, block := range pyprojectDeps.FindAllStringSubmatch(text, -1) {
		for _, item := range pyprojectItem.FindAllStringSubmatch(block[1], -1) {
			raw = append(raw, item[1])
			if label, ok := pythonLibraries[strings.ToLower(item[1])]; ok {
				out = append(out, label)
			}
		}
	}
	if i := strings.Index(text, "[tool.poetry.dependencies]"); i >= 0 {
		section := text[i+len("[tool.poetry.dependencies]"):]
		if j := strings.Index(section, "\n["); j >= 0 {
			section = section[:j]
		}
		for _, m := range poetryDep.FindAllStringSubmatch(section, -1) {
			if strings.EqualFold(m[1], "python") {
				continue
			}
			raw = append(raw, m[1])
			if label, ok := pythonLibraries[strings.ToLower(m[1])]; ok {
				out = append(out, label)
			}
		}
	}
	return out, raw
}

// parseCargoToml reads the dependencies of a Cargo.toml.
func parseCargoToml(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	inDeps := false
	for _, line := range strings.Split(decodeManifestText(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inDeps = line == "[dependencies]" || line == "[dev-dependencies]" ||
				line == "[build-dependencies]"
			continue
		}
		if !inDeps || line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		name, _, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		name = strings.TrimSpace(name)
		name = strings.Trim(name, `"'`)
		if name != "" {
			raw = append(raw, name)
		}
		if label, ok := rustLibraries[name]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

// parsePomXML reads the artifacts of a pom.xml.
func parsePomXML(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	re := regexp.MustCompile(`<artifactId>([^<]+)</artifactId>`)
	for _, m := range re.FindAllStringSubmatch(decodeManifestText(data), -1) {
		raw = append(raw, m[1])
		if label, ok := javaLibraries[m[1]]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

var gradleDep = regexp.MustCompile(`["']([\w.\-]+):([\w.\-]+)(:[^"']*)?["']`)

// parseGradle reads the dependencies of a build.gradle.
func parseGradle(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	for _, m := range gradleDep.FindAllStringSubmatch(decodeManifestText(data), -1) {
		raw = append(raw, m[1]+":"+m[2])
		if label, ok := javaLibraries[m[2]]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

// parseGemfile reads the gems of a Gemfile.
func parseGemfile(data []byte) ([]string, []string) {
	var out []string
	var raw []string
	re := regexp.MustCompile(`(?m)^\s*gem\s+["']([^"']+)["']`)
	for _, m := range re.FindAllStringSubmatch(decodeManifestText(data), -1) {
		raw = append(raw, m[1])
		if label, ok := rubyLibraries[m[1]]; ok {
			out = append(out, label)
		}
	}
	return out, raw
}

// parseComposerJSON reads the packages of a composer.json.
func parseComposerJSON(data []byte) ([]string, []string) {
	var pkg struct {
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return nil, nil
	}
	var out []string
	var raw []string
	for _, group := range []map[string]string{pkg.Require, pkg.RequireDev} {
		for name := range group {
			if name != "php" && !strings.HasPrefix(name, "ext-") {
				raw = append(raw, name)
			}
			if label, ok := phpLibraries[name]; ok {
				out = append(out, label)
			}
		}
	}
	return out, raw
}

// parseDotNet reads the packages of the project files of a .NET project.
func parseDotNet(dir string) ([]string, []string, string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, ""
	}
	var out []string
	var raw []string
	name := ""
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".csproj") {
			continue
		}
		if name == "" {
			name = e.Name()
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		re := regexp.MustCompile(`<PackageReference\s+Include="([^"]+)"`)
		for _, m := range re.FindAllStringSubmatch(decodeManifestText(data), -1) {
			raw = append(raw, m[1])
			if label, ok := dotnetLibraries[m[1]]; ok {
				out = append(out, label)
			}
		}
	}
	return out, raw, name
}

// The libraries the scanner recognizes, by the name they have in the
// manifest of their ecosystem.
var nodeLibraries = map[string]string{
	"react": "React", "react-dom": "React", "vue": "Vue", "nuxt": "Nuxt",
	"next": "Next.js", "@angular/core": "Angular", "svelte": "Svelte",
	"@sveltejs/kit": "SvelteKit", "astro": "Astro", "remix": "Remix",
	"electron": "Electron", "@tauri-apps/api": "Tauri", "react-native": "React Native",
	"expo": "Expo", "ionic": "Ionic", "quasar": "Quasar",
	"vite": "Vite", "webpack": "Webpack", "rollup": "Rollup", "esbuild": "esbuild",
	"typescript": "TypeScript", "tailwindcss": "Tailwind CSS", "sass": "Sass",
	"less": "Less", "postcss": "PostCSS",
	"express": "Express", "koa": "Koa", "fastify": "Fastify", "@nestjs/core": "NestJS",
	"react-router": "React Router", "react-router-dom": "React Router",
	"redux": "Redux", "@reduxjs/toolkit": "Redux Toolkit", "zustand": "Zustand",
	"mobx": "MobX", "pinia": "Pinia", "vuex": "Vuex",
	"antd": "Ant Design", "element-plus": "Element Plus", "@mui/material": "Material UI",
	"bootstrap": "Bootstrap", "storybook": "Storybook",
	"jest": "Jest", "vitest": "Vitest", "playwright": "Playwright",
	"@playwright/test": "Playwright", "cypress": "Cypress",
	"axios": "Axios", "graphql": "GraphQL", "@apollo/server": "Apollo Server",
	"prisma": "Prisma", "@prisma/client": "Prisma", "mongoose": "Mongoose",
	"sequelize": "Sequelize", "typeorm": "TypeORM", "drizzle-orm": "Drizzle ORM",
	"socket.io": "Socket.IO", "three": "Three.js", "d3": "D3", "echarts": "ECharts",
	"chart.js": "Chart.js", "dayjs": "Day.js", "lodash": "Lodash",
}

var goLibraries = map[string]string{
	"github.com/gin-gonic/gin": "Gin", "github.com/labstack/echo/v4": "Echo",
	"github.com/go-chi/chi/v5": "Chi", "github.com/gofiber/fiber/v2": "Fiber",
	"gorm.io/gorm": "GORM", "entgo.io/ent": "ent", "github.com/spf13/cobra": "Cobra",
	"github.com/spf13/viper": "Viper", "go.uber.org/zap": "Zap",
	"github.com/sirupsen/logrus": "Logrus", "github.com/stretchr/testify": "testify",
	"google.golang.org/grpc": "gRPC", "google.golang.org/protobuf": "Protobuf",
	"github.com/google/wire": "Wire", "modernc.org/sqlite": "SQLite",
	"github.com/mattn/go-sqlite3": "SQLite", "github.com/lib/pq": "PostgreSQL",
	"github.com/go-sql-driver/mysql": "MySQL", "github.com/redis/go-redis/v9": "Redis",
	"fyne.io/fyne/v2": "Fyne", "github.com/wailsapp/wails/v2": "Wails",
	"charm.land/bubbletea/v2": "Bubble Tea", "github.com/charmbracelet/bubbletea": "Bubble Tea",
	"github.com/charmbracelet/lipgloss": "Lip Gloss",
	"k8s.io/client-go":                  "Kubernetes", "helm.sh/helm/v3": "Helm",
	"github.com/prometheus/client_golang": "Prometheus", "github.com/go-resty/resty/v2": "Resty",
}

var pythonLibraries = map[string]string{
	"django": "Django", "flask": "Flask", "fastapi": "FastAPI", "starlette": "Starlette",
	"tornado": "Tornado", "numpy": "NumPy", "pandas": "Pandas", "scipy": "SciPy",
	"torch": "PyTorch", "tensorflow": "TensorFlow", "keras": "Keras",
	"requests": "Requests", "httpx": "HTTPX", "sqlalchemy": "SQLAlchemy",
	"pydantic": "Pydantic", "celery": "Celery", "jupyter": "Jupyter",
	"scikit-learn": "scikit-learn", "matplotlib": "Matplotlib", "seaborn": "Seaborn",
	"pytest": "pytest", "beautifulsoup4": "Beautiful Soup", "selenium": "Selenium",
	"playwright": "Playwright", "transformers": "Transformers", "langchain": "LangChain",
	"openai": "OpenAI SDK", "anthropic": "Anthropic SDK", "uvicorn": "Uvicorn",
	"gunicorn": "Gunicorn", "psycopg2": "psycopg2", "pymysql": "PyMySQL",
	"redis": "redis-py", "gradio": "Gradio", "streamlit": "Streamlit",
}

var rustLibraries = map[string]string{
	"actix-web": "Actix Web", "axum": "Axum", "tokio": "Tokio", "rocket": "Rocket",
	"serde": "Serde", "serde_json": "serde_json", "tauri": "Tauri", "clap": "clap",
	"diesel": "Diesel", "bevy": "Bevy", "wasm-bindgen": "wasm-bindgen", "sqlx": "SQLx",
	"anyhow": "anyhow", "tracing": "tracing", "ratatui": "Ratatui",
}

var javaLibraries = map[string]string{
	"spring-boot-starter": "Spring Boot", "spring-boot-starter-web": "Spring Boot",
	"spring-web": "Spring", "spring-webmvc": "Spring MVC", "spring-context": "Spring",
	"spring-security-core": "Spring Security", "mybatis-spring-boot-starter": "MyBatis",
	"dubbo": "Dubbo", "hibernate-core": "Hibernate", "junit-jupiter": "JUnit 5",
	"kotlin-stdlib": "Kotlin", "lombok": "Lombok", "guava": "Guava",
	"logback-classic": "Logback", "slf4j-api": "SLF4J", "netty-all": "Netty",
	"okhttp": "OkHttp", "retrofit": "Retrofit", "flyway-core": "Flyway",
	"liquibase-core": "Liquibase",
}

var rubyLibraries = map[string]string{
	"rails": "Ruby on Rails", "sinatra": "Sinatra", "sidekiq": "Sidekiq",
	"puma": "Puma", "rspec": "RSpec", "devise": "Devise", "pg": "PostgreSQL",
	"sqlite3": "SQLite", "redis": "Redis", "sidekiq-cron": "Sidekiq",
}

var phpLibraries = map[string]string{
	"laravel/framework": "Laravel", "symfony/symfony": "Symfony",
	"symfony/console": "Symfony", "doctrine/orm": "Doctrine",
	"monolog/monolog": "Monolog", "guzzlehttp/guzzle": "Guzzle",
	"phpunit/phpunit": "PHPUnit", "slim/slim": "Slim",
}

var dotnetLibraries = map[string]string{
	"Microsoft.AspNetCore": "ASP.NET Core", "Microsoft.EntityFrameworkCore": "EF Core",
	"Avalonia": "Avalonia", "CommunityToolkit.Mvvm": "MVVM Toolkit",
	"xunit": "xUnit", "NUnit": "NUnit", "Serilog": "Serilog", "AutoMapper": "AutoMapper",
}
