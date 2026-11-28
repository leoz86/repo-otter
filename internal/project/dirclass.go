package project

import "github.com/qiawen/repo-otter/internal/model"

// The special directories, with the class they fall into and the tool they
// belong to. The list follows what the open source world agrees on:
//
//   - github/gitignore, the collection of .gitignore templates GitHub keeps,
//     which names the directory of every tool: node_modules for Node,
//     .idea for JetBrains, target for Rust and Maven, __pycache__ for
//     Python, and so on.
//   - the defaults of Visual Studio Code's files.exclude and search.exclude:
//     .git, .svn, .hg, CVS, .DS_Store, node_modules, bower_components.
//   - the directories ripgrep and git skip by default.
//
// The tool is the one that owns the directory, so that the page can say
// whose it is.
var specialDirs = map[string]model.DirClass{
	// Version control.
	".git":    {Class: model.ClassVCS, Tool: "git"},
	".hg":     {Class: model.ClassVCS, Tool: "mercurial"},
	".svn":    {Class: model.ClassVCS, Tool: "subversion"},
	"CVS":     {Class: model.ClassVCS, Tool: "cvs"},
	".bzr":    {Class: model.ClassVCS, Tool: "bazaar"},
	".fossil": {Class: model.ClassVCS, Tool: "fossil"},
	"_darcs":  {Class: model.ClassVCS, Tool: "darcs"},
	".jj":     {Class: model.ClassVCS, Tool: "jujutsu"},

	// Editors.
	".idea":     {Class: model.ClassIDE, Tool: "jetbrains"},
	".vscode":   {Class: model.ClassIDE, Tool: "vscode"},
	".vs":       {Class: model.ClassIDE, Tool: "visualstudio"},
	".settings": {Class: model.ClassIDE, Tool: "eclipse"},
	".history":  {Class: model.ClassIDE, Tool: "jetbrains"},
	".fleet":    {Class: model.ClassIDE, Tool: "fleet"},

	// Dependencies.
	"node_modules":     {Class: model.ClassDeps, Tool: "node"},
	"bower_components": {Class: model.ClassDeps, Tool: "bower"},
	"vendor":           {Class: model.ClassDeps, Tool: "go"},
	".venv":            {Class: model.ClassDeps, Tool: "python"},
	"venv":             {Class: model.ClassDeps, Tool: "python"},
	"env":              {Class: model.ClassDeps, Tool: "python"},
	"site-packages":    {Class: model.ClassDeps, Tool: "python"},
	".eggs":            {Class: model.ClassDeps, Tool: "python"},
	"Pods":             {Class: model.ClassDeps, Tool: "cocoapods"},
	".gradle":          {Class: model.ClassDeps, Tool: "gradle"},
	".bundle":          {Class: model.ClassDeps, Tool: "bundler"},
	".yarn":            {Class: model.ClassDeps, Tool: "yarn"},
	".pnpm-store":      {Class: model.ClassDeps, Tool: "pnpm"},
	".npm":             {Class: model.ClassDeps, Tool: "npm"},
	".cargo":           {Class: model.ClassDeps, Tool: "cargo"},
	".pub-cache":       {Class: model.ClassDeps, Tool: "pub"},
	".carthage":        {Class: model.ClassDeps, Tool: "carthage"},
	".stack-work":      {Class: model.ClassDeps, Tool: "haskell"},
	".composer":        {Class: model.ClassDeps, Tool: "composer"},
	"elm-stuff":        {Class: model.ClassDeps, Tool: "elm"},
	".nuget":           {Class: model.ClassDeps, Tool: "nuget"},

	// What building leaves behind.
	"target":        {Class: model.ClassBuild, Tool: "rust"},
	"dist":          {Class: model.ClassBuild, Tool: "web"},
	"build":         {Class: model.ClassBuild, Tool: "web"},
	"out":           {Class: model.ClassBuild, Tool: "cmake"},
	".next":         {Class: model.ClassBuild, Tool: "nextjs"},
	".nuxt":         {Class: model.ClassBuild, Tool: "nuxt"},
	".output":       {Class: model.ClassBuild, Tool: "nitro"},
	".svelte-kit":   {Class: model.ClassBuild, Tool: "svelte"},
	".parcel-cache": {Class: model.ClassBuild, Tool: "parcel"},
	".turbo":        {Class: model.ClassBuild, Tool: "turborepo"},
	".angular":      {Class: model.ClassBuild, Tool: "angular"},
	".astro":        {Class: model.ClassBuild, Tool: "astro"},
	".vercel":       {Class: model.ClassBuild, Tool: "vercel"},
	".netlify":      {Class: model.ClassBuild, Tool: "netlify"},
	".serverless":   {Class: model.ClassBuild, Tool: "serverless"},
	".docusaurus":   {Class: model.ClassBuild, Tool: "docusaurus"},
	"DerivedData":   {Class: model.ClassBuild, Tool: "xcode"},
	"bin":           {Class: model.ClassBuild, Tool: "dotnet"},
	"obj":           {Class: model.ClassBuild, Tool: "dotnet"},
	"packages":      {Class: model.ClassBuild, Tool: "dart"},
	".tox":          {Class: model.ClassBuild, Tool: "tox"},
	"htmlcov":       {Class: model.ClassBuild, Tool: "coverage"},
	".class":        {Class: model.ClassBuild, Tool: "java"},

	// Caches and the junk.
	"__pycache__":        {Class: model.ClassCache, Tool: "python"},
	".pytest_cache":      {Class: model.ClassCache, Tool: "pytest"},
	".mypy_cache":        {Class: model.ClassCache, Tool: "mypy"},
	".ruff_cache":        {Class: model.ClassCache, Tool: "ruff"},
	".cache":             {Class: model.ClassCache, Tool: "general"},
	".sass-cache":        {Class: model.ClassCache, Tool: "sass"},
	".ipynb_checkpoints": {Class: model.ClassCache, Tool: "jupyter"},
	".terraform":         {Class: model.ClassCache, Tool: "terraform"},
	".eslintcache":       {Class: model.ClassCache, Tool: "eslint"},
	".stylelintcache":    {Class: model.ClassCache, Tool: "stylelint"},
	".prettiercache":     {Class: model.ClassCache, Tool: "prettier"},
	".nx":                {Class: model.ClassCache, Tool: "nx"},
	"coverage":           {Class: model.ClassCache, Tool: "coverage"},
	".DS_Store":          {Class: model.ClassCache, Tool: "macos"},
	"Thumbs.db":          {Class: model.ClassCache, Tool: "windows"},
	"desktop.ini":        {Class: model.ClassCache, Tool: "windows"},
}

// ClassifyDir tells what a directory is, and whose it is.
func ClassifyDir(name string) model.DirClass {
	if class, ok := specialDirs[name]; ok {
		return class
	}
	return model.DirClass{Class: model.ClassSource}
}

// IsSpecial tells whether a directory is one of the known ones.
func IsSpecial(name string) bool {
	_, ok := specialDirs[name]
	return ok
}
