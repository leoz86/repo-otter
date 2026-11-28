package gitx

import "testing"

func TestSplitRemote(t *testing.T) {
	cases := []struct {
		remote string
		host   string
		owner  string
		repo   string
	}{
		{"https://github.com/egoist/mygo.git", "github.com", "egoist", "mygo"},
		{"git@github.com:egoist/mygo.git", "github.com", "egoist", "mygo"},
		{"ssh://git@gitlab.com/group/sub/proj.git", "gitlab.com", "sub", "proj"},
		{"https://example.com/a/b/c", "example.com", "b", "c"},
	}
	for _, c := range cases {
		host, owner, repo := SplitRemote(c.remote)
		if host != c.host || owner != c.owner || repo != c.repo {
			t.Errorf("SplitRemote(%q) = %q %q %q, want %q %q %q", c.remote, host, owner, repo, c.host, c.owner, c.repo)
		}
	}
}

func TestRemoteWeb(t *testing.T) {
	cases := map[string]string{
		"git@github.com:egoist/mygo.git":     "https://github.com/egoist/mygo",
		"https://gitee.com/taoli/app.git":    "https://gitee.com/taoli/app",
		"ssh://git@gitlab.com/group/sub.git": "https://gitlab.com/group/sub",
		"/Users/shifang/code/local":          "",
		"":                                   "",
	}
	for remote, want := range cases {
		if got := RemoteWeb(remote); got != want {
			t.Errorf("RemoteWeb(%q) = %q, want %q", remote, got, want)
		}
	}
}
