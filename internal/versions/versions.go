// Package versions keeps the record of the versions that were published.
//
// The record is one file, versions.json, and it is the single place where
// the release notes live. It is embedded in the app, so that the About
// page can show what this version is about, and it is published next to
// the installers, so that the website and the app can read the same
// record when they look for a newer version.
//
// The file is written by hand when a version is prepared, and the
// publishing script uploads it.
package versions

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

//go:embed versions.json
var raw []byte

// Release is one published version.
type Release struct {
	// Version is the number of the release, such as 0.1.0-beta.
	Version string `json:"version"`
	// Date is the day it was published, as 2026-11-29.
	Date string `json:"date"`
	// Notes say what the version brings, in every language they are
	// written in. Chinese and English are there from the start.
	Notes map[string][]string `json:"notes"`
}

// NotesFor gives the notes of a release in one language. The language
// that is asked for comes first; then Chinese for the other Chinese
// languages, then English, and then whatever there is.
func (r Release) NotesFor(lang string) []string {
	if notes, ok := r.Notes[lang]; ok && len(notes) > 0 {
		return notes
	}
	if strings.HasPrefix(lang, "zh") {
		if notes, ok := r.Notes["zh-CN"]; ok && len(notes) > 0 {
			return notes
		}
	}
	if notes, ok := r.Notes["en-US"]; ok && len(notes) > 0 {
		return notes
	}
	if notes, ok := r.Notes["zh-CN"]; ok && len(notes) > 0 {
		return notes
	}
	for _, notes := range r.Notes {
		if len(notes) > 0 {
			return notes
		}
	}
	return nil
}

// Record is the whole record: the latest version, and every one of them.
type Record struct {
	// Latest is the version that is out now.
	Latest string `json:"latest"`
	// Releases are the published versions, newest first.
	Releases []Release `json:"releases"`
}

// Embedded is the record that is written into the app.
func Embedded() Record {
	var record Record
	if err := json.Unmarshal(raw, &record); err != nil {
		return Record{Latest: "0.0.0"}
	}
	return record
}

// Parse reads a record from what the website hands out.
func Parse(data []byte) (Record, error) {
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, fmt.Errorf("版本记录读不出来：%w", err)
	}
	return record, nil
}

// NotesFor gives the notes of one version in one language.
func (r Record) NotesFor(version, lang string) []string {
	release, ok := r.Release(version)
	if !ok {
		return nil
	}
	return release.NotesFor(lang)
}

// Release finds the record of one version.
func (r Record) Release(version string) (Release, bool) {
	for _, release := range r.Releases {
		if release.Version == version {
			return release, true
		}
	}
	return Release{}, false
}

// Newer tells whether a version is newer than another one. The numbers
// are compared one by one, and a version with a suffix (0.2.0-beta) is
// older than the same one without (0.2.0).
func Newer(a, b string) bool {
	return compare(a, b) > 0
}

// compare says how a is to b: negative, zero or positive.
func compare(a, b string) int {
	an, as := split(a)
	bn, bs := split(b)
	for i := 0; i < len(an) || i < len(bn); i++ {
		x, y := 0, 0
		if i < len(an) {
			x = an[i]
		}
		if i < len(bn) {
			y = bn[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	// The same numbers: the one without a suffix is the newer one.
	switch {
	case as == bs:
		return 0
	case as == "":
		return 1
	case bs == "":
		return -1
	case as < bs:
		return -1
	default:
		return 1
	}
}

// split takes a version apart into its numbers and its suffix.
func split(version string) ([]int, string) {
	version = strings.TrimSpace(version)
	suffix := ""
	if i := strings.IndexAny(version, "-+"); i >= 0 {
		suffix = version[i+1:]
		version = version[:i]
	}
	var numbers []int
	for _, part := range strings.Split(version, ".") {
		n, err := strconv.Atoi(part)
		if err != nil {
			n = 0
		}
		numbers = append(numbers, n)
	}
	return numbers, suffix
}
