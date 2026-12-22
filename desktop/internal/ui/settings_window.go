// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/backup"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type settingsWindowState struct {
	page           string
	query          string
	querySig       *ui.Signal[string]
	lastQuery      string
	searchRef      ui.Element
	scrolls        map[string]*ui.ScrollState
	confirm        *confirmation
	network        *networkSettingsDraft
	appearance     *appearanceDraft
	backupPending  *backup.Bundle
	toast          string
	saveGen        uint64
	loginPending   bool
	loginBefore    bool
	networkRestart bool
}

func (a *workspace) openSettings(page string) {
	if page != "" {
		a.settings.page = page
	}
	if a.settings.page == "" {
		a.settings.page = "network"
	}
	if w := a.setWin; w != nil && !w.IsDestroyed() {
		w.Show()
		w.Focus()
		a.invalidate()
		return
	}
	a.settings.network = a.newNetworkSettings()
	a.settings.appearance = a.appearanceDraft(a.cfg.Peek())
	a.settings.backupPending = nil
	a.settings.toast = ""
	if a.settings.querySig == nil {
		a.settings.querySig = ui.NewSignal(a.settings.query)
	}
	w := mygo.NewWindow(framed(mygo.WindowOptions{
		Title: a.tr("设置"), Width: 800, Height: 515, MinWidth: 700, MinHeight: 480,
		StateKey: "settings-v2", Content: ui.View(a.settingsWindowView),
	}))
	a.setWin = w
	a.applyWindowMaterial(w)
	w.OnClosed(func() {
		if a.setWin == w {
			a.setWin = nil
		}
		a.settings.query = ""
		a.settings.querySig = nil
		a.settings.confirm = nil
	})
	w.Show()
	w.Focus()
}

func (a *workspace) settingsWindowView() {
	ui.Effect(func() {
		cfg := a.cfg.Get()
		_ = ui.Untrack(func() bool { a.applyTheme(cfg); return true })
	})
	if a.settings.querySig != nil {
		ui.Watch(func() string { return a.settings.querySig.Get() }, func(v, _ string) { a.settings.query = v })
	}
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.settingsView()
	})
}

const settingsSearchH = 28

func (a *workspace) settingsView() {
	c := ui.Current()
	pal := paletteFor()
	if a.settings.toast != "" {
		c.Toast(a.settings.toast)
		a.settings.toast = ""
	}
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { a.settings.searchRef.Focus() })
	row := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	windowBackground(pal)
	row.Children(func() {
		top := float32(topBar)
		if ownControls {
			top = barMid - settingsSearchH/2
		}
		vibrant := c.Vibrancy()
		material := a.cfg.Peek().Material
		sidebarMaterial(ui.Column().Style(s.Width(200), s.NoShrink(true), s.Padding(top, 10, 8, 10), s.Gap(5)), vibrant, material, pal).Children(func() {
			if !ownControls {
				ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(barMid), s.Padding(0, 0, 0, 0)).DragWindow().PassThrough(true)
			}
			a.settingsSearch(pal)
			for _, p := range settingsPages {
				a.settingsNav(pal, p)
			}
			ui.Spacer()
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(2, 8), s.Background(pal.divider))
			link := ui.ButtonBase().Key("open-data").Label(a.tr("打开数据目录")).Tooltip(a.root).Style(
				s.Padding(6, 10), s.Gap(6), s.Radius(7), s.Align(s.Center), s.TextColor(pal.textMuted),
				s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
			)
			link.Children(func() {
				ui.Icon(folderIcon).Style(s.Width(13), s.Height(13))
				ui.Text(a.tr("打开数据目录")).Style(s.FontSize(fontPx(12.5)), s.SingleLine(true))
			})
			link.OnClick(func() {
				mygo.Shell.OpenPath(a.root)
			})
		})
		windowPane(pal).Children(func() {
			ui.Dynamic(func() {
				query := ""
				if a.settings.querySig != nil {
					query = strings.TrimSpace(a.settings.querySig.Get())
				}
				page := a.settingsPage(pageID(a.settings.page))
				if a.settings.scrolls == nil {
					a.settings.scrolls = map[string]*ui.ScrollState{}
				}
				scrollKey := page.id
				if query != "" {
					scrollKey = "search"
					if a.settings.lastQuery != query {
						a.settings.lastQuery = query
						a.settings.scrolls["search"] = nil
					}
				} else {
					a.settings.lastQuery = ""
				}
				sc := a.settings.scrolls[scrollKey]
				if sc == nil {
					sc = ui.NewScrollState()
					a.settings.scrolls[scrollKey] = sc
				}
				ui.Row().Style(s.NoShrink(true), s.Height(headerH), s.Align(s.Center), s.Padding(0, headerRight, 0, pageInset)).DragWindow().Children(func() {
					title := a.tr(page.title)
					if query != "" {
						title = a.tr("搜索结果")
					}
					ui.Text(title).Style(s.FontSize(fontPx(17)), s.FontWeight(650), s.TextColor(pal.text), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
					ui.Spacer()
					a.windowControls(pal, a.setWin)
				})
				scrollArea("page-"+scrollKey, func() {
					ui.Column().Style(s.Gap(22)).Children(func() {
						if query != "" {
							a.settingsSearchResultsBody(pal, query)
							return
						}
						switch page.id {
						case "network":
							a.settingsNetworkPage(pal)
						case "controller":
							a.controllerPage(pal)
						case "startup":
							a.settingsStartupPage(pal)
						case "appearance":
							a.appearancePage(pal)
						case "backup":
							a.backupPage(pal)
						case "about":
							a.settingsAboutPage(pal)
						}
					})
				}).TrackScroll(sc)
			})
		})
	})
	if a.settings.confirm != nil {
		confirmDialog(pal, &a.settings.confirm)
	}
}

func pageID(title string) string {
	for _, p := range settingsPages {
		if p.title == title || p.id == title {
			return p.id
		}
	}
	return "network"
}

func (a *workspace) settingsSearch(pal *palette) {
	query := a.settings.querySig
	if query == nil {
		query = ui.NewSignal(a.settings.query)
		a.settings.querySig = query
	}
	input := a.searchInput(pal, "search", query, a.tr("搜索设置"), nil, settingsSearchH, nil)
	input.Ref(&a.settings.searchRef)
}

func (a *workspace) settingsNav(pal *palette, p settingsPage) {
	sel := strings.TrimSpace(a.settings.query) == "" && pageID(a.settings.page) == p.id
	item := ui.ButtonBase().Key(p.id).Label(a.tr(p.title)).Style(navRow(pal))
	if sel {
		item.Style(pal.selectionFill())
	}
	if !sel {
		item.OnClick(func() {
			a.settings.page = p.title
			a.settings.query = ""
			if a.settings.querySig != nil {
				a.settings.querySig.Set("")
			}
			a.settings.lastQuery = ""
			a.invalidate()
		})
	}
	item.Children(func() {
		navigationIcon(p.icon, p.color)
		ui.Text(a.tr(p.title)).Style(s.FontSize(fontPx(13.5)), s.MinWidth(0), s.Ellipsis("…"), s.TextColor(pal.text), s.SingleLine(true)).TooltipTruncated()
	})
}
