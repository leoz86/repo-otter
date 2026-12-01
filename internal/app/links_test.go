package app

import "testing"

func TestIsWebURL(t *testing.T) {
	tests := []struct {
		url  string
		want bool
	}{
		{"https://example.com/path?q=1", true},
		{"http://localhost:5173/", true},
		{" https://example.com ", true},
		{"", false},
		{"/relative/path", false},
		{"mailto:user@example.com", false},
		{"file:///tmp/readme.html", false},
		{"https://", false},
	}
	for _, tt := range tests {
		if got := isWebURL(tt.url); got != tt.want {
			t.Errorf("isWebURL(%q) = %v, want %v", tt.url, got, tt.want)
		}
	}
}

func TestOpenExternalRejectsNonWebURL(t *testing.T) {
	service := &RepoService{}
	if err := service.OpenExternal("file:///tmp/readme.html"); err != errInvalidExternalURL {
		t.Fatalf("OpenExternal(file URL) error = %v, want %v", err, errInvalidExternalURL)
	}
}
