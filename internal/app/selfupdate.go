package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/egoist/mygo"
)

// 自更新的错误提示。
var (
	errSelfUpdateDisabled = errors.New("这个版本不能自己更新，请到官网下载新版本")
	errSelfUpdateNone     = errors.New("没有可安装的新版本")
)

// SelfUpdateProgress 是自更新下载的进度。
type SelfUpdateProgress struct {
	// Downloaded 是已经下载的字节数。
	Downloaded int64 `json:"downloaded"`
	// Total 是整个更新包的字节数。
	Total int64 `json:"total"`
}

// SelfUpdateInfo 说明能不能自己更新，以及有没有新版本。
type SelfUpdateInfo struct {
	// Enabled 说明这个版本带自更新（构建时写入了更新源与公钥），
	// 并且装在能写入的地方。
	Enabled bool `json:"enabled"`
	// Available 说明有更新的版本可以安装。
	Available bool `json:"available"`
	// Version 是那个新版本的版本号。
	Version string `json:"version"`
	// Notes 是新版本的发布说明（Markdown）。
	Notes string `json:"notes"`
}

// SelfUpdateProgressEvent 在自更新下载时发出。
var SelfUpdateProgressEvent = mygo.NewEvent[SelfUpdateProgress]("selfUpdateProgress")

// SelfUpdate 看看能不能自己更新，以及有没有新版本。
//
// 它只读更新源，不改动任何东西。
func (s *RepoService) SelfUpdate(ctx context.Context) (SelfUpdateInfo, error) {
	info := SelfUpdateInfo{Enabled: mygo.Updater.Enabled()}
	if !info.Enabled {
		return info, nil
	}
	update, err := mygo.Updater.Check(ctx)
	if err != nil {
		return info, fmt.Errorf("检查更新失败：%w", err)
	}
	if update == nil {
		return info, nil
	}
	info.Available = true
	info.Version = update.Version
	info.Notes = update.Notes
	return info, nil
}

// InstallUpdate 下载新版本、装上，然后重新启动应用。
//
// 下载的进度通过 SelfUpdateProgressEvent 发给页面。装好后应用会退出，
// 新的版本由新的进程接手。
func (s *RepoService) InstallUpdate(ctx context.Context) error {
	if !mygo.Updater.Enabled() {
		return errSelfUpdateDisabled
	}
	update, err := mygo.Updater.Check(ctx)
	if err != nil {
		return fmt.Errorf("检查更新失败：%w", err)
	}
	if update == nil {
		return errSelfUpdateNone
	}
	err = update.Install(ctx, func(downloaded, total int64) {
		_ = SelfUpdateProgressEvent.Broadcast(SelfUpdateProgress{
			Downloaded: downloaded,
			Total:      total,
		})
	})
	if err != nil {
		return fmt.Errorf("安装新版本失败：%w", err)
	}
	// 应用退出时会把装好的新版本打开。
	mygo.App.Relaunch()
	return nil
}
