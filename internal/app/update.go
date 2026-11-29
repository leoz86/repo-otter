package app

import (
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/model"
	"github.com/qiawen/repo-otter/internal/versions"
)

// recordURL is where the record of the versions is published. It sits
// next to the pictures of the website, and is read by the app when the
// user asks whether there is a newer version.
const recordURL = "https://static.repootter.dev/versions.json"

// downloadURL is where the installers are.
const downloadURL = "https://repootter.dev/#download"

// Versions returns the record of the versions that is written into the
// app: what this version is about, and what came before it.
func (s *RepoService) Versions() model.VersionRecord {
	record := versions.Embedded()
	out := model.VersionRecord{Latest: record.Latest}
	for _, release := range record.Releases {
		out.Releases = append(out.Releases, model.VersionRelease{
			Version: release.Version,
			Date:    release.Date,
			Notes:   release.Notes,
		})
	}
	return out
}

// CheckUpdate asks the website for the record of the versions, and says
// whether one of them is newer than the one that runs.
//
// It is the only thing the app ever asks of the network, and it is only
// done when the user asks for it.
func (s *RepoService) CheckUpdate() (model.UpdateInfo, error) {
	current := mygo.App.Version()
	info := model.UpdateInfo{
		Current: current,
		Latest:  current,
		URL:     downloadURL,
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(recordURL)
	if err != nil {
		return info, fmt.Errorf("连不上版本记录：%w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return info, fmt.Errorf("版本记录返回了 %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return info, fmt.Errorf("版本记录读不出来：%w", err)
	}
	record, err := versions.Parse(data)
	if err != nil {
		return info, err
	}

	info.Latest = record.Latest
	if release, ok := record.Release(record.Latest); ok {
		info.Date = release.Date
		info.Notes = release.Notes
	}
	info.Newer = versions.Newer(record.Latest, current)
	return info, nil
}
