package app

import "testing"

func TestEditorsAreListed(t *testing.T) {
	service := &RepoService{}
	editors := service.Editors()
	if len(editors) == 0 {
		t.Fatal("没有列出任何编辑器")
	}
	seen := map[string]bool{}
	for _, editor := range editors {
		if editor.ID == "" || editor.Name == "" || editor.Command == "" {
			t.Fatalf("编辑器信息不全: %+v", editor)
		}
		if seen[editor.ID] {
			t.Fatalf("编辑器 id 重复: %s", editor.ID)
		}
		seen[editor.ID] = true
		if editor.Installed && editor.Path == "" {
			t.Fatalf("%s 已安装但没有路径", editor.Name)
		}
	}
	for _, id := range []string{"vscode", "cursor", "zed", "idea", "webstorm"} {
		if !seen[id] {
			t.Fatalf("缺少编辑器: %s", id)
		}
	}
}

func TestOpenWithUnknownEditor(t *testing.T) {
	service := &RepoService{}
	if err := service.OpenWith("/tmp", "not-an-editor"); err == nil {
		t.Fatal("用不认识的编辑器打开时应当报错")
	}
}
