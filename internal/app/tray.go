package app

import (
	_ "embed"
	"log"
	"runtime"
	"sync"

	"github.com/egoist/mygo"

	"github.com/qiawen/repo-otter/internal/model"
)

//go:embed tray_icon.png
var trayIconColorPNG []byte

//go:embed tray_icon_template.png
var trayIconTemplatePNG []byte

// OpenAtLoginChangedEvent is broadcast whenever the open-at-login setting
// changes (including from the native system tray menu) so the frontend UI
// stays in sync.
var OpenAtLoginChangedEvent = mygo.NewEvent[bool]("openAtLoginChanged")

// trayLabels holds localized menu labels for the system tray menu.
type trayLabels struct {
	show        string
	openAtLogin string
	quit        string
}

func trayLabelsFor(lang string) trayLabels {
	switch lang {
	case model.LangZhTW:
		return trayLabels{
			show:        "顯示主視窗",
			openAtLogin: "開機自動啟動",
			quit:        "結束 RepoOtter",
		}
	case model.LangJaJP:
		return trayLabels{
			show:        "メインウィンドウを表示",
			openAtLogin: "ログイン時に自動起動",
			quit:        "RepoOtter を終了",
		}
	case model.LangEnUS:
		return trayLabels{
			show:        "Show RepoOtter",
			openAtLogin: "Launch at Login",
			quit:        "Quit RepoOtter",
		}
	default:
		return trayLabels{
			show:        "显示主窗口",
			openAtLogin: "开机自动启动",
			quit:        "退出 RepoOtter",
		}
	}
}

// trayIconAsset picks the platform-appropriate tray icon bytes and whether the
// icon is a monochrome template image. macOS tints template icons to match the
// menu bar; Windows and Linux show the full-color rounded app icon.
func trayIconAsset(goos string) ([]byte, bool) {
	if goos == "darwin" {
		return trayIconTemplatePNG, true
	}
	return trayIconColorPNG, false
}

// trayController manages the system tray icon, its native menu, and restoring
// the main window when activated from the tray, Dock, or a second instance.
type trayController struct {
	svc *RepoService

	mu        sync.Mutex
	win       *mygo.Window
	tray      *mygo.Tray
	menu      *mygo.Menu
	showItem  *mygo.MenuItem
	loginItem *mygo.MenuItem
	quitItem  *mygo.MenuItem
}

func newTrayController(svc *RepoService) *trayController {
	return &trayController{svc: svc}
}

func (tc *trayController) setWindow(win *mygo.Window) {
	tc.mu.Lock()
	tc.win = win
	tc.mu.Unlock()
}

func (tc *trayController) hasTray() bool {
	tc.mu.Lock()
	defer tc.mu.Unlock()
	return tc.tray != nil
}

func (tc *trayController) showWindow() {
	tc.mu.Lock()
	win := tc.win
	tc.mu.Unlock()
	if win == nil || win.IsDestroyed() {
		return
	}
	if runtime.GOOS == "darwin" && mygo.App.IsHidden() {
		mygo.App.Show()
	}
	if win.IsMinimized() {
		win.Restore()
	}
	win.Show()
	win.Focus()
	mygo.App.Focus()
}

func (tc *trayController) initTray() {
	lang := tc.svc.currentLang()
	labels := trayLabelsFor(lang)
	openAtLogin := tc.svc.openAtLoginState()

	showItem := &mygo.MenuItem{
		ID:    "show",
		Label: labels.show,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			tc.showWindow()
		},
	}
	loginItem := &mygo.MenuItem{
		ID:      "open-at-login",
		Label:   labels.openAtLogin,
		Type:    mygo.MenuItemCheckbox,
		Checked: openAtLogin,
		Click: func(item *mygo.MenuItem, _ *mygo.Window) {
			desired := item.IsChecked()
			go func() {
				if err := tc.svc.SetOpenAtLogin(desired); err != nil {
					log.Printf("repo-otter: set open at login: %v", err)
					tc.sync()
				}
			}()
		},
	}
	quitItem := &mygo.MenuItem{
		ID:    "quit",
		Label: labels.quit,
		Click: func(*mygo.MenuItem, *mygo.Window) {
			mygo.App.Quit()
		},
	}

	menu := mygo.NewMenu([]*mygo.MenuItem{
		showItem,
		mygo.Separator(),
		loginItem,
		mygo.Separator(),
		quitItem,
	})

	icon, isTemplate := trayIconAsset(runtime.GOOS)
	tray, err := mygo.NewTray(mygo.TrayOptions{
		ID:             "main",
		Icon:           icon,
		IconIsTemplate: isTemplate,
		ToolTip:        "RepoOtter",
		Menu:           menu,
	})
	if err != nil {
		log.Printf("repo-otter: tray unavailable: %v", err)
		return
	}
	tray.OnClick(func() {
		tc.showWindow()
	})

	tc.mu.Lock()
	tc.tray = tray
	tc.menu = menu
	tc.showItem = showItem
	tc.loginItem = loginItem
	tc.quitItem = quitItem
	tc.mu.Unlock()
}

// sync updates the native tray menu labels and checkbox to reflect the current
// language and open-at-login state.
func (tc *trayController) sync() {
	tc.mu.Lock()
	showItem := tc.showItem
	loginItem := tc.loginItem
	quitItem := tc.quitItem
	tc.mu.Unlock()
	if showItem == nil || loginItem == nil || quitItem == nil {
		return
	}
	labels := trayLabelsFor(tc.svc.currentLang())
	showItem.SetLabel(labels.show)
	loginItem.SetLabel(labels.openAtLogin)
	loginItem.SetChecked(tc.svc.openAtLoginState())
	quitItem.SetLabel(labels.quit)
}

func (tc *trayController) destroy() {
	tc.mu.Lock()
	tray := tc.tray
	tc.tray = nil
	tc.menu = nil
	tc.showItem = nil
	tc.loginItem = nil
	tc.quitItem = nil
	tc.mu.Unlock()
	if tray != nil {
		tray.Destroy()
	}
}
