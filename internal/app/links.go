package app

import (
	"net/url"
	"strings"

	"github.com/egoist/mygo"
)

// isWebURL reports whether raw is an absolute HTTP(S) URL.
func isWebURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	return err == nil && u.Host != "" && (strings.EqualFold(u.Scheme, "http") || strings.EqualFold(u.Scheme, "https"))
}

func sameOrigin(a, b *url.URL) bool {
	return strings.EqualFold(a.Scheme, b.Scheme) && strings.EqualFold(a.Host, b.Host)
}

func openExternalURL(raw string) {
	if isWebURL(raw) {
		_ = mygo.Shell.OpenExternal(strings.TrimSpace(raw))
	}
}

// configureLinkHandling keeps web navigation out of the app window. Links
// opened in a new window and main-frame navigations both go to the system
// browser instead.
func configureLinkHandling(win *mygo.Window) {
	page := win.Page()
	page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
		if !req.UserInitiated || !isWebURL(req.URL) {
			return nil
		}
		go openExternalURL(req.URL)
		return nil
	})

	page.OnWillNavigate(func(e *mygo.NavigateEvent) {
		next, err := url.Parse(e.URL)
		if err != nil {
			e.PreventDefault()
			return
		}
		current, err := url.Parse(page.URL())
		if err == nil && current.Scheme != "" && sameOrigin(current, next) {
			return
		}
		e.PreventDefault()
		if e.UserInitiated && isWebURL(e.URL) {
			go openExternalURL(e.URL)
		}
	})

	page.OnContextMenu(func(e *mygo.ContextMenuEvent) {
		e.Menu.Remove(
			mygo.ContextMenuBack,
			mygo.ContextMenuForward,
			mygo.ContextMenuReload,
			mygo.ContextMenuStop,
			mygo.ContextMenuOpenLink,
			mygo.ContextMenuOpenLinkInNewWindow,
			mygo.ContextMenuOpenImageInNewWindow,
			mygo.ContextMenuOpenFrameInNewWindow,
			mygo.ContextMenuOpenMediaInNewWindow,
		)
	})
}
