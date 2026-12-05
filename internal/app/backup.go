package app

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/model"
)

var errUnknownExportFormat = errors.New("不支持的导出格式")

// ExportConfig opens a native save dialog and writes the user's portable
// configuration (tags, auto-tag rules, notes, pinned projects, excludes,
// custom openers and defaults) to a JSON file.
func (s *RepoService) ExportConfig(ctx context.Context) (model.BackupResult, error) {
	if err := s.setup(); err != nil {
		return model.BackupResult{}, err
	}
	defaultName := fmt.Sprintf("repootter-config-%s.json", time.Now().Format("2006-01-02"))
	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       "导出配置备份",
		DefaultPath: defaultName,
		Filters: []mygo.FileFilter{
			{Name: "JSON", Extensions: []string{"json"}},
		},
	})
	if err != nil {
		return model.BackupResult{}, err
	}
	if path == "" {
		return model.BackupResult{Canceled: true}, nil
	}
	backup := s.store.ExportBackup()
	data, err := json.MarshalIndent(backup, "", "  ")
	if err != nil {
		return model.BackupResult{}, err
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return model.BackupResult{}, err
	}
	count := len(backup.Tags) + len(backup.Rules) + len(backup.Notes) + len(backup.Pinned) + len(backup.CustomOpeners)
	return model.BackupResult{Path: path, Count: count}, nil
}

// ImportConfig opens a native file picker and merges a previously exported
// RepoOtter JSON backup into the current store.
func (s *RepoService) ImportConfig(ctx context.Context) (model.BackupResult, error) {
	if err := s.setup(); err != nil {
		return model.BackupResult{}, err
	}
	paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
		Parent: mygo.CallerWindow(ctx),
		Title:  "导入配置备份",
		Filters: []mygo.FileFilter{
			{Name: "JSON", Extensions: []string{"json"}},
		},
	})
	if err != nil {
		return model.BackupResult{}, err
	}
	if len(paths) == 0 {
		return model.BackupResult{Canceled: true}, nil
	}
	data, err := os.ReadFile(paths[0])
	if err != nil {
		return model.BackupResult{}, err
	}
	var backup model.ConfigBackup
	if err := json.Unmarshal(data, &backup); err != nil {
		return model.BackupResult{}, errors.New("配置文件格式无效")
	}
	count, err := s.store.ImportBackup(backup)
	if err != nil {
		return model.BackupResult{}, err
	}
	return model.BackupResult{Path: paths[0], Count: count}, nil
}

// ExportInventory exports all scanned projects as a Markdown table, CSV file,
// or machine-migration clone shell script ("markdown", "csv", "clone-script").
func (s *RepoService) ExportInventory(ctx context.Context, format string) (model.BackupResult, error) {
	if err := s.setup(); err != nil {
		return model.BackupResult{}, err
	}
	date := time.Now().Format("2006-01-02")
	var defaultName, title string
	var filters []mygo.FileFilter
	switch format {
	case "markdown":
		defaultName = fmt.Sprintf("repootter-inventory-%s.md", date)
		title = "导出项目清单 (Markdown)"
		filters = []mygo.FileFilter{{Name: "Markdown", Extensions: []string{"md"}}}
	case "csv":
		defaultName = fmt.Sprintf("repootter-inventory-%s.csv", date)
		title = "导出项目清单 (CSV)"
		filters = []mygo.FileFilter{{Name: "CSV", Extensions: []string{"csv"}}}
	case "clone-script":
		defaultName = fmt.Sprintf("repootter-migrate-%s.sh", date)
		title = "导出换机迁移脚本"
		filters = []mygo.FileFilter{{Name: "Shell Script", Extensions: []string{"sh"}}}
	default:
		return model.BackupResult{}, errUnknownExportFormat
	}

	path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{
		Parent:      mygo.CallerWindow(ctx),
		Title:       title,
		DefaultPath: defaultName,
		Filters:     filters,
	})
	if err != nil {
		return model.BackupResult{}, err
	}
	if path == "" {
		return model.BackupResult{Canceled: true}, nil
	}

	projects := s.CachedProjects()
	sort.Slice(projects, func(i, j int) bool { return projects[i].Path < projects[j].Path })

	content, err := buildInventoryContent(format, projects, s.store.Roots())
	if err != nil {
		return model.BackupResult{}, err
	}
	perm := os.FileMode(0o644)
	if format == "clone-script" {
		perm = 0o755
	}
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		return model.BackupResult{}, err
	}
	return model.BackupResult{Path: path, Count: len(projects)}, nil
}

// buildInventoryContent formats the project inventory into Markdown, CSV, or a
// portable migration shell script.
func buildInventoryContent(format string, projects []model.Project, roots []model.Root) (string, error) {
	switch format {
	case "markdown":
		var b strings.Builder
		b.WriteString("# RepoOtter Project Inventory\n\n")
		fmt.Fprintf(&b, "Exported: %s · %d projects\n\n", time.Now().Format("2006-01-02 15:04"), len(projects))
		b.WriteString("| Name | Ecosystem | Stack | Size | Remote | Tags | Note | Path |\n")
		b.WriteString("|---|---|---|---|---|---|---|---|\n")
		for _, p := range projects {
			remote := p.RemoteWeb
			if remote == "" {
				remote = p.Remote
			}
			fmt.Fprintf(&b, "| %s | %s | %s | %s | %s | %s | %s | `%s` |\n",
				mdEscape(p.Name),
				mdEscape(p.Ecosystem),
				mdEscape(strings.Join(p.Stack, ", ")),
				humanBytes(p.TotalSize),
				mdEscape(remote),
				mdEscape(strings.Join(p.Tags, ", ")),
				mdEscape(p.Note),
				mdEscape(p.Path),
			)
		}
		return b.String(), nil

	case "csv":
		var b strings.Builder
		w := csv.NewWriter(&b)
		_ = w.Write([]string{"Name", "Path", "Ecosystem", "Stack", "TotalBytes", "SourceBytes", "Remote", "Branch", "GitEmail", "Tags", "Note"})
		for _, p := range projects {
			_ = w.Write([]string{
				p.Name,
				p.Path,
				p.Ecosystem,
				strings.Join(p.Stack, "; "),
				fmt.Sprintf("%d", p.TotalSize),
				fmt.Sprintf("%d", p.SourceSize),
				p.Remote,
				p.Branch,
				p.GitEmail,
				strings.Join(p.Tags, "; "),
				p.Note,
			})
		}
		w.Flush()
		return b.String(), w.Error()

	case "clone-script":
		var b strings.Builder
		b.WriteString("#!/usr/bin/env bash\n")
		b.WriteString("set -euo pipefail\n\n")
		fmt.Fprintf(&b, "# RepoOtter migration script — generated %s\n", time.Now().Format("2006-01-02 15:04"))
		b.WriteString("# Usage: bash this-script.sh [TARGET_BASE_DIR]\n")
		b.WriteString("BASE_DIR=\"${1:-$PWD}\"\n\n")

		var localOnly []model.Project
		var cloneable []model.Project
		for _, p := range projects {
			if p.IsWorktree {
				continue
			}
			if strings.TrimSpace(p.Remote) == "" {
				localOnly = append(localOnly, p)
			} else {
				cloneable = append(cloneable, p)
			}
		}

		if len(localOnly) > 0 {
			b.WriteString("# ============================================================\n")
			fmt.Fprintf(&b, "# LOCAL-ONLY PROJECTS (%d) — NO GIT REMOTE! Back these up manually:\n", len(localOnly))
			for _, p := range localOnly {
				fmt.Fprintf(&b, "#   - %s (%s)\n", p.Path, humanBytes(p.TotalSize))
			}
			b.WriteString("# ============================================================\n\n")
		}

		seen := map[string]bool{}
		for _, p := range cloneable {
			rel := relativeToAnyRoot(p.Path, roots)
			if seen[rel] {
				continue
			}
			seen[rel] = true
			fmt.Fprintf(&b, "if [ ! -d \"$BASE_DIR/%s\" ]; then\n", shellEscapeDouble(rel))
			fmt.Fprintf(&b, "  mkdir -p \"$BASE_DIR/%s\"\n", shellEscapeDouble(filepath.ToSlash(filepath.Dir(rel))))
			fmt.Fprintf(&b, "  git clone %s \"$BASE_DIR/%s\"\n", shellQuote(p.Remote), shellEscapeDouble(rel))
			b.WriteString("fi\n")
		}
		return b.String(), nil
	}
	return "", errUnknownExportFormat
}

func relativeToAnyRoot(projectPath string, roots []model.Root) string {
	cleanProj := filepath.Clean(projectPath)
	for _, r := range roots {
		cleanRoot := filepath.Clean(r.Path)
		rel, err := filepath.Rel(cleanRoot, cleanProj)
		if err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			return filepath.ToSlash(filepath.Join(filepath.Base(cleanRoot), rel))
		}
	}
	return filepath.Base(cleanProj)
}

func mdEscape(s string) string {
	s = strings.ReplaceAll(s, "|", `\|`)
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func shellEscapeDouble(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	s = strings.ReplaceAll(s, `$`, `\$`)
	s = strings.ReplaceAll(s, "`", "\\`")
	return s
}

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for v := n / unit; v >= unit; v /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
