package app

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Editor is a program that opens a project.
type Editor struct {
	// ID is what the page sends back when the editor is picked.
	ID string `json:"id"`
	// Name is what the user sees.
	Name string `json:"name"`
	// Command is the program that opens a project.
	Command string `json:"command"`
	// Installed tells whether the program was found on this machine.
	Installed bool `json:"installed"`
	// Path is where it was found.
	Path string `json:"path"`
}

// knownEditor is one of the editors the app knows.
type knownEditor struct {
	ID      string
	Name    string
	Command string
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
}

// knownEditors are the editors a project can be opened with. Each of them
// takes the folder of the project as its argument.
var knownEditors = []knownEditor{
	{
		ID: "vscode", Name: "Visual Studio Code", Command: "code",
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
		ID: "cursor", Name: "Cursor", Command: "cursor",
		Paths: []string{
			"/Applications/Cursor.app/Contents/Resources/app/bin/cursor",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/cursor/Cursor.exe",
			"%ProgramFiles%/cursor/Cursor.exe",
		},
	},
	{
		ID: "zed", Name: "Zed", Command: "zed",
		Paths: []string{
			"/Applications/Zed.app/Contents/MacOS/zed",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Programs/Zed/Zed.exe",
			"%ProgramFiles%/Zed/Zed.exe",
		},
	},
	{
		ID: "idea", Name: "IntelliJ IDEA", Command: "idea",
		Paths: []string{
			"/Applications/IntelliJ IDEA.app/Contents/bin/idea",
			"/Applications/IntelliJ IDEA CE.app/Contents/bin/idea",
		},
		Product: "IntelliJ IDEA",
		Exe:     "idea64.exe",
	},
	{
		ID: "webstorm", Name: "WebStorm", Command: "webstorm",
		Paths: []string{
			"/Applications/WebStorm.app/Contents/bin/webstorm",
		},
		Product: "WebStorm",
		Exe:     "webstorm64.exe",
	},
	{
		ID: "pycharm", Name: "PyCharm", Command: "pycharm",
		Paths: []string{
			"/Applications/PyCharm.app/Contents/bin/pycharm",
		},
		Product: "PyCharm",
		Exe:     "pycharm64.exe",
	},
	{
		ID: "goland", Name: "GoLand", Command: "goland",
		Paths: []string{
			"/Applications/GoLand.app/Contents/bin/goland",
		},
		Product: "GoLand",
		Exe:     "goland64.exe",
	},
	{
		ID: "rubymine", Name: "RubyMine", Command: "rubymine",
		Paths: []string{
			"/Applications/RubyMine.app/Contents/bin/rubymine",
		},
		Product: "RubyMine",
		Exe:     "rubymine64.exe",
	},
	{
		ID: "studio", Name: "Android Studio", Command: "studio",
		Paths: []string{
			"/Applications/Android Studio.app/Contents/bin/studio",
		},
		WinPaths: []string{
			"%LOCALAPPDATA%/Android/Android Studio/bin/studio64.exe",
			"%ProgramFiles%/Android/Android Studio/bin/studio64.exe",
		},
	},
	{
		ID: "xcode", Name: "Xcode", Command: "xed",
		Paths: []string{
			"/Applications/Xcode.app/Contents/Developer/usr/bin/xed",
		},
	},
	{
		ID: "sublime", Name: "Sublime Text", Command: "subl",
		Paths: []string{
			"/Applications/Sublime Text.app/Contents/SharedSupport/bin/subl",
		},
		WinPaths: []string{
			"%ProgramFiles%/Sublime Text/sublime_text.exe",
			"%ProgramFiles(x86)%/Sublime Text/sublime_text.exe",
			"%LOCALAPPDATA%/Programs/Sublime Text/sublime_text.exe",
		},
	},
}

var (
	errNoEditor      = errors.New("没有找到这个编辑器")
	errUnknownEditor = errors.New("不认识这个编辑器")
)

// Editors are the editors the app knows, and which of them are installed on
// this machine.
func (s *RepoService) Editors() []Editor {
	out := make([]Editor, 0, len(knownEditors))
	for _, known := range knownEditors {
		editor := Editor{ID: known.ID, Name: known.Name, Command: known.Command}
		if path, ok := lookEditor(known); ok {
			editor.Installed = true
			editor.Path = path
		}
		out = append(out, editor)
	}
	return out
}

// lookEditor finds the program of an editor: first where the shell would
// find it, then where it usually is.
func lookEditor(known knownEditor) (string, bool) {
	if path, err := exec.LookPath(known.Command); err == nil {
		return path, true
	}
	switch runtime.GOOS {
	case "darwin":
		for _, candidate := range known.Paths {
			if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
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
				if info, err := os.Stat(full); err == nil && !info.IsDir() {
					return full, true
				}
			}
		}
	case "windows":
		return windowsEditorPath(known, os.Getenv)
	}
	return "", false
}

// windowsEditorPath finds the program of an editor on Windows, for the
// editors whose command line is not on the PATH. The paths of the program
// are known, but where they are depends on the machine, so they are looked
// for in the places they are usually installed in.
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
// family in a directory. The folder of the program carries the version, so
// it is looked for by the name it starts with.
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
		// The JetBrains Toolbox keeps the version in a folder of its own.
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
				// The variable is not set on this machine: the path is
				// not the one it was written for.
				return ""
			}
			out.WriteString(value)
		}
		path = path[start+1+end+1:]
	}
}

// OpenWith opens the project at path in the editor with this id.
func (s *RepoService) OpenWith(path string, id string) error {
	if err := s.setup(); err != nil {
		return err
	}
	for _, known := range knownEditors {
		if known.ID != id {
			continue
		}
		bin, ok := lookEditor(known)
		if !ok {
			return errNoEditor
		}
		cmd := exec.Command(bin, path)
		cmd.Dir = path
		if err := cmd.Start(); err != nil {
			return err
		}
		go func() { _ = cmd.Wait() }()
		// The project was opened, so it is one of the recent ones.
		_ = s.store.MarkOpened(path)
		return nil
	}
	return errUnknownEditor
}
