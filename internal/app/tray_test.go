package app

import (
	"bytes"
	"errors"
	"image/png"
	"testing"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/store"
)

func TestTrayIconAssetsAreValidPNG(t *testing.T) {
	cases := []struct {
		goos         string
		wantTemplate bool
	}{
		{goos: "darwin", wantTemplate: true},
		{goos: "windows", wantTemplate: false},
		{goos: "linux", wantTemplate: false},
	}
	for _, tc := range cases {
		data, tmpl := trayIconAsset(tc.goos)
		if tmpl != tc.wantTemplate {
			t.Errorf("trayIconAsset(%q) template = %v, want %v", tc.goos, tmpl, tc.wantTemplate)
		}
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("trayIconAsset(%q) invalid PNG: %v", tc.goos, err)
		}
		if cfg.Width != 64 || cfg.Height != 64 {
			t.Errorf("trayIconAsset(%q) size = %dx%d, want 64x64", tc.goos, cfg.Width, cfg.Height)
		}
	}
}

func TestTrayLabelsForAllLanguages(t *testing.T) {
	langs := []string{model.LangZhCN, model.LangZhTW, model.LangJaJP, model.LangEnUS, "unknown"}
	for _, lang := range langs {
		labels := trayLabelsFor(lang)
		if labels.show == "" || labels.openAtLogin == "" || labels.quit == "" {
			t.Errorf("trayLabelsFor(%q) has empty label: %+v", lang, labels)
		}
	}
	if got := trayLabelsFor(model.LangEnUS); got.openAtLogin != "Launch at Login" {
		t.Errorf("en-US openAtLogin = %q, want Launch at Login", got.openAtLogin)
	}
	if got := trayLabelsFor(model.LangZhCN); got.openAtLogin != "开机自动启动" {
		t.Errorf("zh-CN openAtLogin = %q, want 开机自动启动", got.openAtLogin)
	}
}

func TestServiceOpenAtLoginSyncsStateAndTray(t *testing.T) {
	st, err := store.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	osEnabled := false
	syncCount := 0
	svc := &RepoService{
		store: st,
		openAtLoginReader: func() bool {
			return osEnabled
		},
		openAtLoginWriter: func(open bool) error {
			osEnabled = open
			return nil
		},
		traySync: func() {
			syncCount++
		},
	}
	// Mark setup done since store is injected directly.
	svc.once.Do(func() {})

	if svc.Settings().OpenAtLogin {
		t.Fatal("OpenAtLogin should start false")
	}

	if err := svc.SetOpenAtLogin(true); err != nil {
		t.Fatalf("SetOpenAtLogin(true) failed: %v", err)
	}
	if !osEnabled || !st.OpenAtLogin() || !svc.Settings().OpenAtLogin {
		t.Fatalf("expected OpenAtLogin=true everywhere (os=%v store=%v settings=%v)",
			osEnabled, st.OpenAtLogin(), svc.Settings().OpenAtLogin)
	}
	if syncCount != 1 {
		t.Fatalf("syncCount = %d, want 1", syncCount)
	}

	// Simulate the user turning it off in OS System Settings externally.
	osEnabled = false
	if svc.Settings().OpenAtLogin {
		t.Fatal("Settings().OpenAtLogin should reflect OS state when disabled externally")
	}

	// Simulate an OS error (e.g. approval required); stored value should stay false.
	wantErr := errors.New("approval required")
	svc.openAtLoginWriter = func(bool) error { return wantErr }
	if err := svc.SetOpenAtLogin(true); !errors.Is(err, wantErr) {
		t.Fatalf("err = %v, want %v", err, wantErr)
	}
	if st.OpenAtLogin() {
		t.Fatal("store.OpenAtLogin should revert to actual OS state on error")
	}
	if syncCount != 2 {
		t.Fatalf("syncCount = %d, want 2", syncCount)
	}

	// Language switch should also trigger tray label sync.
	if err := svc.SetLanguage(model.LangEnUS); err != nil {
		t.Fatalf("SetLanguage failed: %v", err)
	}
	if syncCount != 3 {
		t.Fatalf("syncCount = %d after SetLanguage, want 3", syncCount)
	}
}
