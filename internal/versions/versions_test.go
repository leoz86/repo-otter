package versions

import "testing"

func TestNewer(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.2.0", "0.1.0", true},
		{"0.1.1", "0.1.0", true},
		{"0.1.0", "0.1.0", false},
		{"0.1.0", "0.2.0", false},
		// A version with a suffix is older than the same one without.
		{"0.1.0", "0.1.0-beta", true},
		{"0.1.0-beta", "0.1.0", false},
		{"0.1.0-beta2", "0.1.0-beta", true},
		{"0.1.0-beta", "0.1.0-beta2", false},
		// The numbers of different lengths.
		{"0.2", "0.1.9", true},
		{"0.1.0.1", "0.1.0", true},
	}
	for _, c := range cases {
		if got := Newer(c.a, c.b); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestEmbedded(t *testing.T) {
	record := Embedded()
	if record.Latest == "" {
		t.Fatal("写进应用里的版本记录没有最新版本")
	}
	if len(record.Releases) == 0 {
		t.Fatal("写进应用里的版本记录没有版本")
	}
	if _, ok := record.Release(record.Latest); !ok {
		t.Errorf("版本记录里没有最新的那个版本：%s", record.Latest)
	}
	for _, release := range record.Releases {
		if release.Version == "" {
			t.Error("版本记录里有版本没有号")
		}
	}
}

func TestParse(t *testing.T) {
	record, err := Parse([]byte(`{"latest":"1.2.0","releases":[{"version":"1.2.0","date":"2026-01-02","notes":{"zh-CN":["a"],"en-US":["b"]}}]}`))
	if err != nil {
		t.Fatalf("读版本记录出错：%v", err)
	}
	if record.Latest != "1.2.0" {
		t.Errorf("最新版本是 %q", record.Latest)
	}
	release, ok := record.Release("1.2.0")
	if !ok {
		t.Fatal("找不到 1.2.0")
	}
	if release.Date != "2026-01-02" || len(release.Notes["zh-CN"]) != 1 {
		t.Errorf("版本内容不对：%+v", release)
	}
	if len(release.Notes["en-US"]) != 1 {
		t.Errorf("英文说明不对：%+v", release)
	}
	if _, err := Parse([]byte("not json")); err == nil {
		t.Error("读坏的版本记录没有报错")
	}
}
