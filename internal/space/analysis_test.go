package space

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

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

func TestAnalyzeSpace(t *testing.T) {
	root := t.TempDir()
	write(t, filepath.Join(root, "src", "main.ts"), strings.Repeat("a", 1000))
	write(t, filepath.Join(root, "src", "util.ts"), strings.Repeat("b", 500))
	write(t, filepath.Join(root, "README.md"), strings.Repeat("c", 100))
	write(t, filepath.Join(root, "node_modules", "left-pad", "index.js"), strings.Repeat("d", 2000))
	write(t, filepath.Join(root, "dist", "bundle.js"), strings.Repeat("e", 300))

	analysis := Analyze(root, model.SpaceOptions{MaxDepth: 4, MaxChildren: 40, IncludeDeps: true})
	if analysis.Total != 3900 {
		t.Errorf("total = %d, want 3900", analysis.Total)
	}
	if analysis.Files != 5 {
		t.Errorf("files = %d, want 5", analysis.Files)
	}
	if analysis.Tree == nil {
		t.Fatal("no tree")
	}
	if analysis.Tree.Size != 3900 {
		t.Errorf("tree size = %d, want 3900", analysis.Tree.Size)
	}

	// The children of the root add up to the whole.
	var sum int64
	for _, child := range analysis.Tree.Children {
		sum += child.Size
	}
	if sum != 3900 {
		t.Errorf("children add up to %d, want 3900", sum)
	}

	// The dependencies are their own part.
	var dep int64
	for _, part := range analysis.ByCategory {
		if part.Kind == "deps" {
			dep = part.Size
		}
	}
	if dep != 2000 {
		t.Errorf("dependencies = %d, want 2000", dep)
	}

	// The languages are known.
	langs := map[string]int64{}
	for _, part := range analysis.ByLanguage {
		langs[part.Name] = part.Size
	}
	if langs["TypeScript"] != 1500 {
		t.Errorf("TypeScript = %d, want 1500", langs["TypeScript"])
	}

	// The tree stops at the depth it is given.
	shallow := Analyze(root, model.SpaceOptions{MaxDepth: 1, MaxChildren: 40, IncludeDeps: true})
	for _, child := range shallow.Tree.Children {
		if child.Kind == "dir" && len(child.Children) != 0 {
			t.Errorf("%q has children at depth 1", child.Name)
		}
	}

	// Without the dependencies and the build output, they are not counted.
	without := Analyze(root, model.SpaceOptions{MaxDepth: 4, MaxChildren: 40, IncludeDeps: false})
	if without.Total != 1600 {
		t.Errorf("total without dependencies = %d, want 1600", without.Total)
	}
}
