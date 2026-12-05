package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/qiawen/repo-otter/internal/model"
)

// Editor is a program (editor, terminal, or custom opener) that opens a project.
type Editor struct {
	// ID is what the page sends back when the editor is picked.
	ID string `json:"id"`
	// Name is what the user sees.
	Name string `json:"name"`
	// Kind is "editor" or "terminal".
	Kind string `json:"kind"`
	// Custom tells whether the user defined this opener.
	Custom bool `json:"custom"`
	// Command is the program or template that opens a project.
	Command string `json:"command"`
	// Installed tells whether the program was found on this machine.
	Installed bool `json:"installed"`
	// Path is where it was found.
	Path string `json:"path"`
}

// knownEditor is one of the editors or terminals the app knows.
type knownEditor struct {
	ID      string
	Name    string
	Kind    string // "editor" or "terminal"
	Command string
	// AppBundle is a macOS .app bundle name (e.g. "Terminal.app") launched via
	// `open -a <bundle> <path>` when no direct CLI is preferred.
	AppBundle string
	// TermArgs builds the argument list for launching a terminal in dir.
	TermArgs func(bin, dir string) []string
	// Paths are where the program may be, when it is not on the PATH.
	Paths []string
	// WinPaths are where the program may be on Windows, when it is not on
	// the PATH. They may hold %VARIABLE% placeholders, such as
	// %LOCALAPPDATA%.
	WinPaths []string
	// Product is the name of the folder of the JetBrains family, such as
	// "IntelliJ IDEA". Its version is in the folder name too, so the
	// folder is looked for by the name it starts with.
	Product string
	// Exe is the program inside the folder of a JetBrains family editor.
	Exe string
	// OnlyOS restricts detection to specific runtime.GOOS values when non-empty.
	OnlyOS []string
}

// knownEditors are the editors and terminals a project can be opened with.
var knownEditors = []knownEditor{
	{
		ID: "vscode", Name: "Visual Studio Code", Kind: "editor", Command: "code",
		Paths: []string{
			"/Applications/Visual Studio Code.app/Contents/Resources/app/bin/code",
			"/Applications/Visual Studio Code - Insiders.app/Contents/Resources/app/bin/code",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/Microsoft VS Code/Code.exe",
			"%ProgramFiles%/Microsoft VS Code/Code.exe",
			"%LOCALAPPDATA%/Programs/Microsoft VS Code - Insiders/Code.exe",
			"%ProgramFiles%/Microsoft VS Code - Insiders/Code.exe",
		},
	},
	{
		ID: "cursor", Name: "Cursor", Kind: "editor", Command: "cursor",
		Paths: []string{
			"/Applications/Cursor.app/Contents/Resources/app/bin/cursor",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/cursor/Cursor.exe",
			"%ProgramFiles%/cursor/Cursor.exe",
		},
	},
	{
		ID: "windsurf", Name: "Windsurf", Kind: "editor", Command: "windsurf",
		Paths: []string{
			"/Applications/Windsurf.app/Contents/Resources/app/bin/windsurf",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/Windsurf/Windsurf.exe",
			"%ProgramFiles%/Windsurf/Windsurf.exe",
		},
	},
	{
		ID: "trae", Name: "Trae", Kind: "editor", Command: "trae",
		Paths: []string{
			"/Applications/Trae.app/Contents/Resources/app/bin/marscode",
			"/Applications/Trae.app/Contents/Resources/app/bin/trae",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/Trae/Trae.exe",
			"%ProgramFiles%/Trae/Trae.exe",
		},
	},
	{
		ID: "zed", Name: "Zed", Kind: "editor", Command: "zed",
		Paths: []string{
			"/Applications/Zed.app/Contents/MacOS/zed",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/Zed/Zed.exe",
			"%ProgramFiles%/Zed/Zed.exe",
		},
	},
	{
		ID: "idea", Name: "IntelliJ IDEA", Kind: "editor", Command: "idea",
		Paths: []string{
			"/Applications/IntelliJ IDEA.app/Contents/bin/idea",
			"/Applications/IntelliJ IDEA CE.app/Contents/bin/idea",
		},
		Product: "IntelliJ IDEA",
		Exe:     "idea64.exe",
	},
	{
		ID: "webstorm", Name: "WebStorm", Kind: "editor", Command: "webstorm",
		Paths: []string{
			"/Applications/WebStorm.app/Contents/bin/webstorm",
		},
		Product: "WebStorm",
		Exe:     "webstorm64.exe",
	},
	{
		ID: "pycharm", Name: "PyCharm", Kind: "editor", Command: "pycharm",
		Paths: []string{
			"/Applications/PyCharm.app/Contents/bin/pycharm",
		},
		Product: "PyCharm",
		Exe:     "pycharm64.exe",
	},
	{
		ID: "goland", Name: "GoLand", Kind: "editor", Command: "goland",
		Paths: []string{
			"/Applications/GoLand.app/Contents/bin/goland",
		},
		Product: "GoLand",
		Exe:     "goland64.exe",
	},
	{
		ID: "rubymine", Name: "RubyMine", Kind: "editor", Command: "rubymine",
		Paths: []string{
			"/Applications/RubyMine.app/Contents/bin/rubymine",
		},
		Product: "RubyMine",
		Exe:     "rubymine64.exe",
	},
	{
		ID: "studio", Name: "Android Studio", Kind: "editor", Command: "studio",
		Paths: []string{
			"/Applications/Android Studio.app/Contents/bin/studio",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Android/Android Studio/bin/studio64.exe",
			"%ProgramFiles%/Android/Android Studio/bin/studio64.exe",
		},
	},
	{
		ID: "xcode", Name: "Xcode", Kind: "editor", Command: "xed",
		Paths: []string{
			"/Applications/Xcode.app/Contents/Developer/usr/bin/xed",
		},
		OnlyOS: []string{"darwin"},
	},
	{
		ID: "sublime", Name: "Sublime Text", Kind: "editor", Command: "subl",
		Paths: []string{
			"/Applications/Sublime Text.app/Contents/SharedSupport/bin/subl",
		},
		WinPaths: []string{
			"%ProgramFiles%/Sublime Text/sublime_text.exe",
			"%ProgramFiles(x86)%/Sublime Text/sublime_text.exe",
			"%LOCALAPPDATA%/Programs/Sublime Text/sublime_text.exe",
		},
	},

	// Terminals
	{
		ID: "terminal-macos", Name: "Terminal", Kind: "terminal", Command: "Terminal.app",
		AppBundle: "Terminal",
		Paths:     []string{"/System/Applications/Utilities/Terminal.app"},
		OnlyOS:    []string{"darwin"},
	},
	{
		ID: "iterm2", Name: "iTerm2", Kind: "terminal", Command: "iTerm.app",
		AppBundle: "iTerm",
		Paths:     []string{"/Applications/iTerm.app"},
		OnlyOS:    []string{"darwin"},
	},
	{
		ID: "ghostty", Name: "Ghostty", Kind: "terminal", Command: "ghostty",
		AppBundle: "Ghostty",
		Paths:     []string{"/Applications/Ghostty.app"},
		TermArgs:  func(_, dir string) []string { return []string{"--working-directory=" + dir} },
		OnlyOS:    []string{"darwin", "linux"},
	},
	{
		ID: "warp", Name: "Warp", Kind: "terminal", Command: "warp",
		AppBundle: "Warp",
		Paths:     []string{"/Applications/Warp.app"},
		OnlyOS:    []string{"darwin"},
	},
	{
		ID: "kitty", Name: "Kitty", Kind: "terminal", Command: "kitty",
		AppBundle: "kitty",
		Paths:     []string{"/Applications/kitty.app"},
		TermArgs:  func(_, dir string) []string { return []string{"--directory", dir} },
		OnlyOS:    []string{"darwin", "linux"},
	},
	{
		ID: "alacritty", Name: "Alacritty", Kind: "terminal", Command: "alacritty",
		AppBundle: "Alacritty",
		Paths:     []string{"/Applications/Alacritty.app"},
		TermArgs:  func(_, dir string) []string { return []string{"--working-directory", dir} },
		OnlyOS:    []string{"darwin", "linux", "windows"},
	},
	{
		ID: "wezterm", Name: "WezTerm", Kind: "terminal", Command: "wezterm",
		AppBundle: "WezTerm",
		Paths:     []string{"/Applications/WezTerm.app"},
		TermArgs:  func(_, dir string) []string { return []string{"start", "--cwd", dir} },
		OnlyOS:    []string{"darwin", "linux", "windows"},
	},
	{
		ID: "wt", Name: "Windows Terminal", Kind: "terminal", Command: "wt",
		WinPaths: []string{"%LOCALAPPDATA%/Microsoft/WindowsApps/wt.exe"},
		TermArgs: func(_, dir string) []string { return []string{"-d", dir} },
		OnlyOS:   []string{"windows"},
	},
	{
		ID: "powershell", Name: "PowerShell", Kind: "terminal", Command: "pwsh",
		WinPaths: []string{
			"%ProgramFiles%/PowerShell/7/pwsh.exe",
			"%SystemRoot%/System32/WindowsPowerShell/v1.0/powershell.exe",
		},
		TermArgs: func(_, dir string) []string { return []string{"-NoExit", "-WorkingDirectory", dir} },
		OnlyOS:   []string{"windows"},
	},
	{
		ID: "gnome-terminal", Name: "GNOME Terminal", Kind: "terminal", Command: "gnome-terminal",
		TermArgs: func(_, dir string) []string { return []string{"--working-directory=" + dir} },
		OnlyOS:   []string{"linux"},
	},
	{
		ID: "konsole", Name: "Konsole", Kind: "terminal", Command: "konsole",
		TermArgs: func(_, dir string) []string { return []string{"--workdir", dir} },
		OnlyOS:   []string{"linux"},
	},
}

var (
	errNoEditor      = errors.New("没有找到这个编辑器")
	errUnknownEditor = errors.New("不认识这个编辑器")
)

func matchesOS(only []string) bool {
	if len(only) == 0 {
		return true
	}
	for _, item := range only {
		if item == runtime.GOOS {
			return true
		}
	}
	return false
}

// Editors returns all built-in editors, terminals, and user-defined custom
// openers along with whether they are installed on this machine.
func (s *RepoService) Editors() []Editor {
	_ = s.setup()
	out := make([]Editor, 0, len(knownEditors)+4)
	for _, known := range knownEditors {
		if !matchesOS(known.OnlyOS) {
			continue
		}
		kind := known.Kind
		if kind == "" {
			kind = "editor"
		}
		editor := Editor{ID: known.ID, Name: known.Name, Kind: kind, Command: known.Command}
		if path, ok := lookEditor(known); ok {
			editor.Installed = true
			editor.Path = path
		}
		out = append(out, editor)
	}
	if s.store != nil {
		for _, custom := range s.store.CustomOpeners() {
			out = append(out, Editor{
				ID:        custom.ID,
				Name:      custom.Name,
				Kind:      custom.Kind,
				Custom:    true,
				Command:   custom.Command,
				Installed: true,
				Path:      custom.Command,
			})
		}
	}
	return out
}

// CustomOpeners returns the user-defined openers.
func (s *RepoService) CustomOpeners() []model.CustomOpener {
	if err := s.setup(); err != nil {
		return nil
	}
	return s.store.CustomOpeners()
}

// SaveCustomOpener adds or updates a user-defined opener.
func (s *RepoService) SaveCustomOpener(opener model.CustomOpener) (model.CustomOpener, error) {
	if err := s.setup(); err != nil {
		return model.CustomOpener{}, err
	}
	return s.store.SaveCustomOpener(opener)
}

// DeleteCustomOpener removes a user-defined opener by ID.
func (s *RepoService) DeleteCustomOpener(id string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.DeleteCustomOpener(id)
}

// SetDefaultOpener saves the user's preferred editor or terminal ID.
func (s *RepoService) SetDefaultOpener(kind string, id string) error {
	if err := s.setup(); err != nil {
		return err
	}
	return s.store.SetDefaultOpener(kind, id)
}

// OpenInDefault opens path in the user's preferred editor or terminal, falling
// back to the first installed program of that kind.
func (s *RepoService) OpenInDefault(path string, kind string) error {
	if err := s.setup(); err != nil {
		return err
	}
	if kind != "terminal" {
		kind = "editor"
	}
	preferred := s.store.DefaultOpener(kind)
	if preferred != "" {
		if err := s.OpenWith(path, preferred); err == nil {
			return nil
		}
	}
	for _, ed := range s.Editors() {
		if ed.Kind == kind && ed.Installed {
			return s.OpenWith(path, ed.ID)
		}
	}
	return errNoEditor
}

// lookEditor finds the program of an editor or terminal: first on PATH, then
// in common application directories.
func lookEditor(known knownEditor) (string, bool) {
	// On macOS, check .app bundles first for bundle-launched terminals so
	// `open -a <bundle>` works reliably even without CLI symlinks.
	if runtime.GOOS == "darwin" && known.AppBundle != "" {
		if appPath, ok := findMacBundle(known.Paths); ok {
			return appPath, true
		}
	}
	if known.Command != "" && !strings.HasSuffix(known.Command, ".app") {
		if path, err := exec.LookPath(known.Command); err == nil {
			return path, true
		}
	}
	switch runtime.GOOS {
	case "darwin":
		for _, candidate := range known.Paths {
			if info, err := os.Stat(candidate); err == nil && (!info.IsDir() || strings.HasSuffix(candidate, ".app")) {
				return candidate, true
			}
		}
		if home, err := os.UserHomeDir(); err == nil {
			for _, candidate := range known.Paths {
				relative := candidate
				if strings.HasPrefix(candidate, "/Applications") {
					relative = filepath.Join("Applications", candidate[len("/Applications"):])
				}
				full := filepath.Join(home, relative)
				if info, err := os.Stat(full); err == nil && (!info.IsDir() || strings.HasSuffix(full, ".app")) {
					return full, true
				}
			}
		}
	case "windows":
		return windowsEditorPath(known, os.Getenv)
	}
	return "", false
}

func findMacBundle(paths []string) (string, bool) {
	home, _ := os.UserHomeDir()
	for _, candidate := range paths {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate, true
		}
		if home != "" && strings.HasPrefix(candidate, "/Applications") {
			full := filepath.Join(home, "Applications", candidate[len("/Applications"):])
			if info, err := os.Stat(full); err == nil && info.IsDir() {
				return full, true
			}
		}
	}
	return "", false
}

// windowsEditorPath finds the program of an editor on Windows, for the
// editors whose command line is not on the PATH.
func windowsEditorPath(known knownEditor, getenv func(string) string) (string, bool) {
	for _, candidate := range known.WinPaths {
		full := expandPercent(candidate, getenv)
		if full == "" {
			continue
		}
		if info, err := os.Stat(full); err == nil && !info.IsDir() {
			return full, true
		}
	}
	if known.Product != "" {
		for _, root := range jetBrainsRoots {
			full := expandPercent(root, getenv)
			if full == "" {
				continue
			}
			if found, ok := findJetBrainsIn(full, known.Product, known.Exe); ok {
				return found, true
			}
		}
	}
	return "", false
}

// jetBrainsRoots are where the editors of the JetBrains family install
// themselves on Windows.
var jetBrainsRoots = []string{
	"%ProgramFiles%/JetBrains",
	"%LOCALAPPDATA%/Programs/JetBrains Toolbox/apps",
}

// findJetBrainsIn looks for the program of an editor of the JetBrains
// family in a directory.
func findJetBrainsIn(root, product, exe string) (string, bool) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", false
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		if !strings.HasPrefix(strings.ToLower(entry.Name()), strings.ToLower(product)) {
			continue
		}
		dir := filepath.Join(root, entry.Name())
		candidate := filepath.Join(dir, "bin", exe)
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, true
		}
		children, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, child := range children {
			if !child.IsDir() {
				continue
			}
			candidate := filepath.Join(dir, child.Name(), "bin", exe)
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
				return candidate, true
			}
		}
	}
	return "", false
}

// expandPercent replaces the %VARIABLE% of a path with the value of the
// environment variable. Windows paths are written in this form.
func expandPercent(path string, getenv func(string) string) string {
	var out strings.Builder
	for {
		start := strings.Index(path, "%")
		if start < 0 {
			out.WriteString(path)
			return out.String()
		}
		end := strings.Index(path[start+1:], "%")
		if end < 0 {
			out.WriteString(path)
			return out.String()
		}
		name := path[start+1 : start+1+end]
		out.WriteString(path[:start])
		if name != "" {
			value := getenv(name)
			if value == "" {
				return ""
			}
			out.WriteString(value)
		}
		path = path[start+1+end+1:]
	}
}

// OpenWith opens the project at path in the editor, terminal, or custom opener
// with this id.
func (s *RepoService) OpenWith(path string, id string) error {
	if err := s.setup(); err != nil {
		return err
	}
	// Built-in editors and terminals.
	for _, known := range knownEditors {
		if known.ID != id {
			continue
		}
		bin, ok := lookEditor(known)
		if !ok {
			return errNoEditor
		}
		var cmd *exec.Cmd
		if runtime.GOOS == "darwin" && known.AppBundle != "" && strings.HasSuffix(bin, ".app") {
			cmd = exec.Command("open", "-a", bin, path)
		} else if known.TermArgs != nil {
			cmd = exec.Command(bin, known.TermArgs(bin, path)...)
		} else {
			cmd = exec.Command(bin, path)
		}
		cmd.Dir = path
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { _ = cmd.Wait() }()
		_ = s.store.MarkOpened(path)
		return nil
	}

	// Custom user-defined openers.
	for _, custom := range s.store.CustomOpeners() {
		if custom.ID != id {
			continue
		}
		cmd, err := buildCustomCommand(custom.Command, path)
		if err != nil {
			return err
		}
		cmd.Dir = path
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { _ = cmd.Wait() }()
		_ = s.store.MarkOpened(path)
		return nil
	}
	return errUnknownEditor
}

// buildCustomCommand parses a custom opener template safely without invoking a
// shell. If the command contains "{path}", that placeholder is replaced with
// the project path; otherwise the path is appended as the final argument.
func buildCustomCommand(template, projectPath string) (*exec.Cmd, error) {
	tokens := splitCommandArgs(template)
	if len(tokens) == 0 {
		return nil, errNoEditor
	}
	hasPlaceholder := false
	for i, tok := range tokens {
		if strings.Contains(tok, "{path}") {
			tokens[i] = strings.ReplaceAll(tok, "{path}", projectPath)
			hasPlaceholder = true
		}
	}
	if !hasPlaceholder {
		tokens = append(tokens, projectPath)
	}
	// On macOS, if the user points directly at an .app bundle, open it with `open -a`.
	if runtime.GOOS == "darwin" && strings.HasSuffix(tokens[0], ".app") {
		args := append([]string{"-a", tokens[0]}, tokens[1:]...)
		return exec.Command("open", args...), nil
	}
	return exec.Command(tokens[0], tokens[1:]...), nil
}

// splitCommandArgs splits a command line string respecting single and double
// quotes without shell interpretation.
func splitCommandArgs(input string) []string {
	var args []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false

	for _, r := range input {
		if escaped {
			cur.WriteRune(r)
			escaped = false
			continue
		}
		if r == '\\' && !inSingle {
			escaped = true
			continue
		}
		if r == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if r == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if (r == ' ' || r == '\t') && !inSingle && !inDouble {
			if cur.Len() > 0 {
				args = append(args, cur.String())
				cur.Reset()
			}
			continue
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		args = append(args, cur.String())
	}
	return args
}
