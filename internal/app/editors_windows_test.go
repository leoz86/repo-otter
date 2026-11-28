package app

import (
	"os"
	"path/filepath"
	"testing"
)

// fakeEnv makes an environment for the Windows paths: the variables point
// into a directory of the test, and everything else is not set.
func fakeEnv(dir string) func(string) string {
	return func(name string) string {
		switch name {
		case "LOCALAPPDATA":
			return filepath.Join(dir, "LocalAppData")
		case "ProgramFiles":
			return filepath.Join(dir, "Program Files")
		case "ProgramFiles(x86)":
			return filepath.Join(dir, "Program Files (x86)")
		}
		return ""
	}
}

// makeFile creates a file, with the folders above it.
func makeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("建目录失败: %v", err)
	}
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatalf("写文件失败: %v", err)
	}
}

func TestExpandPercent(t *testing.T) {
	getenv := func(name string) string {
		if name == "LOCALAPPDATA" {
			return `C:\Users\ada\AppData\Local`
		}
		return ""
	}
	got := expandPercent("%LOCALAPPDATA%/Programs/code", getenv)
	want := `C:\Users\ada\AppData\Local/Programs/code`
	if got != want {
		t.Fatalf("展开后不对: %s", got)
	}
	if got := expandPercent("%NOT_SET%/Programs/code", getenv); got != "" {
		t.Fatalf("变量没设置时应当放弃这个路径: %s", got)
	}
	if got := expandPercent("plain/path", getenv); got != "plain/path" {
		t.Fatalf("没有变量的路径应当原样留下: %s", got)
	}
}

func TestWindowsFindsVSCodeAndCursor(t *testing.T) {
	dir := t.TempDir()
	getenv := fakeEnv(dir)
	makeFile(t, filepath.Join(dir, "LocalAppData", "Programs", "Microsoft VS Code", "Code.exe"))
	makeFile(t, filepath.Join(dir, "LocalAppData", "Programs", "cursor", "Cursor.exe"))

	for _, id := range []string{"vscode", "cursor"} {
		var known knownEditor
		for _, k := range knownEditors {
			if k.ID == id {
				known = k
			}
		}
		if known.ID == "" {
			t.Fatalf("缺少编辑器: %s", id)
		}
		path, ok := windowsEditorPath(known, getenv)
		if !ok {
			t.Fatalf("没有认出已安装的 %s", known.Name)
		}
		if filepath.Base(path) == "" {
			t.Fatalf("路径不对: %s", path)
		}
	}
}

func TestWindowsFindsJetBrains(t *testing.T) {
	dir := t.TempDir()
	getenv := fakeEnv(dir)
	// The folder of a JetBrains editor carries the version.
	makeFile(t, filepath.Join(dir, "Program Files", "JetBrains", "IntelliJ IDEA 2025.1", "bin", "idea64.exe"))

	var known knownEditor
	for _, k := range knownEditors {
		if k.ID == "idea" {
			known = k
		}
	}
	path, ok := windowsEditorPath(known, getenv)
	if !ok {
		t.Fatal("没有认出已安装的 IntelliJ IDEA")
	}
	if filepath.Base(path) != "idea64.exe" {
		t.Fatalf("路径不对: %s", path)
	}
}

func TestWindowsFindsJetBrainsToolbox(t *testing.T) {
	dir := t.TempDir()
	// The JetBrains Toolbox keeps the version in a folder of its own.
	makeFile(t, filepath.Join(dir, "apps", "WebStorm-243.1", "243.2.1", "bin", "webstorm64.exe"))

	found, ok := findJetBrainsIn(filepath.Join(dir, "apps"), "WebStorm", "webstorm64.exe")
	if !ok {
		t.Fatal("没有认出 JetBrains Toolbox 里的 WebStorm")
	}
	if filepath.Base(found) != "webstorm64.exe" {
		t.Fatalf("路径不对: %s", found)
	}
}

func TestWindowsPathNotThere(t *testing.T) {
	dir := t.TempDir()
	getenv := fakeEnv(dir)
	var known knownEditor
	for _, k := range knownEditors {
		if k.ID == "zed" {
			known = k
		}
	}
	if _, ok := windowsEditorPath(known, getenv); ok {
		t.Fatal("没有安装的编辑器不应当被认出来")
	}
}
