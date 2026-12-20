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
		a.settings.page = "网络"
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
	a.backdrop(pal, row)
	row.Children(func() {
		top := float32(topBar)
		if ownControls {
			top = barMid - settingsSearchH/2
		}
		ui.Column().Style(s.Width(200), s.NoShrink(true), s.Background(pal.sidebar), s.Padding(top, 8, 8, 8), s.Gap(5)).DragWindow().Children(func() {
			a.settingsSearch(pal)
			for _, p := range settingsPages {
				a.settingsNav(pal, p)
			}
			ui.Spacer()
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
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Padding(cardGap, cardGap, cardGap, 0)).Children(func() {
			card := paned(ui.Column().Style(s.Grow(1), s.MinHeight(0), s.Radius(14), s.Background(pal.card)), pal).Style(s.Overflow(s.Clip))
			card.Children(func() {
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
					box := ui.Box().Key("page").Style(s.Grow(1), s.MinHeight(0))
					edgeOn := sc.Y() > 0.5
					box.Children(func() {
						ui.ScrollView().Key("page-"+scrollKey).Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(headerH+16, 24, 28, 24)).
							ScrollbarInsets(s.Pad(headerH, 0, 0, 0)).TrackScroll(sc).Children(func() {
							ui.Column().Style(s.Width(s.Fill), s.Gap(22), s.MaxWidth(620), s.AlignSelf(s.Center)).Children(func() {
								if query != "" {
									a.settingsSearchResultsBody(pal, query)
									return
								}
								switch page.id {
								case "network":
									a.settingsNetworkPage(pal)
								case "startup":
									a.settingsStartupPage(pal)
								case "appearance":
									a.appearancePage(pal)
								case "fonts":
									a.fontsPage(pal)
								case "home":
									a.homeSettingsPage(pal)
								case "kernels":
									a.kernelPage(pal)
								case "controller":
									a.settingsExternalPage(pal)
								case "backup":
									a.backupPage(pal)
								case "about":
									a.settingsAboutPage(pal)
								}
							})
						})
						edgeOpacity := float32(0)
						if edgeOn {
							edgeOpacity = 1
						}
						ui.Box().Key("edge").Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(headerH), s.Background(pal.card), s.Opacity(edgeOpacity)).PassThrough(true)
						ui.Row().Style(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Height(headerH), s.Align(s.Center), s.Padding(0, 10, 0, 24)).DragWindow().Children(func() {
							title := a.tr(page.title)
							if query != "" {
								title = a.tr("搜索结果")
							}
							ui.Text(title).Style(s.FontSize(fontPx(15)), s.FontWeight(650), s.TextColor(pal.text))
							ui.Spacer()
							a.windowControls(pal, a.setWin)
						})
					})
				})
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
	var in ui.Element
	frame := ui.Row().Key("search").Style(s.Height(settingsSearchH), s.Padding(0, 6), s.Gap(6), s.Radius(6), s.Align(s.Center), s.Cursor(s.CursorText), s.Margin(0, 0, 4, 0))
	frame.Children(func() {
		ui.Icon(searchIcon).Style(s.Width(16), s.Height(16), s.TextColor(pal.textFaint), s.NoShrink(true))
		inp := ui.TextInputBase(query).Placeholder(a.tr("搜索设置")).OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape {
				query.Set("")
				return true
			}
			return false
		})
		inp.Key("in")
		inp.Ref(&a.settings.searchRef)
		inp.Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.FontSize(fontPx(14)), s.PlaceholderColor(pal.textFaint)).Label(a.tr("搜索设置"))
		in = inp.Element
	})
	field(frame, in.Focused(), pal)
	frame.Style(
		s.Height(settingsSearchH), s.Background(pal.search), s.BorderColor(pal.search),
		s.Hover(s.BorderColor(pal.search)), s.Focused(s.BorderColor(pal.accent)),
	)
	frame.OnClick(func() {
		a.settings.searchRef.Focus()
	})
}

func (a *workspace) settingsNav(pal *palette, p settingsPage) {
	sel := strings.TrimSpace(a.settings.query) == "" && pageID(a.settings.page) == p.id
	item := ui.ButtonBase().Key(p.id).Label(a.tr(p.title)).Style(
		s.Height(28), s.Padding(0, 8), s.Gap(8), s.Align(s.Center), s.Justify(s.Start), s.Radius(8),
		s.Background(s.Transparent), s.Hover(s.Background(pal.rowHover)),
	)
	if sel {
		item.Style(s.Background(pal.rowSelectedInactive))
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
		fg := pal.text
		ui.Icon(p.icon).Style(s.Width(16), s.Height(16), s.TextColor(fg))
		ui.Text(a.tr(p.title)).Style(s.FontSize(fontPx(13.5)), s.TextColor(fg), s.SingleLine(true))
	})
}
