// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package ui

import (
	"slices"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type settingsWindowState struct {
	page, query    *ui.Signal[string]
	searchRef      ui.Element
	scrolls        pageScrolls
	confirm        *confirmation
	network        *networkSettingsDraft
	appearance     *appearanceDraft
	toast          *Signal[string]
	saveGen        uint64
	savedGen       uint64
	networkRestart bool
	proxyPending   bool
	tunnelPending  bool
}

func (w *settingsWindowState) selectPage(id string) {
	w.page.Set(id)
	w.query.Set("")
}

func (a *workspace) openSettings(page string) {
	if w := a.setWin; w != nil && !w.IsDestroyed() {
		if page != "" {
			w.Update(func() { a.settings.selectPage(pageID(page)) })
		}
		w.Show()
		w.Focus()
		return
	}
	if a.settings.page == nil || page != "" {
		a.settings.page = ui.NewSignal(pageID(page))
	}
	a.settings.query = ui.NewSignal("")
	a.settings.network = a.newNetworkSettings()
	a.settings.appearance = a.appearanceDraft(a.cfg.Peek())
	a.settings.toast = NewSignal("")
	w := mygo.NewWindow(framed(mygo.WindowOptions{
		Title: a.tr("设置"), Width: 800, Height: 515, MinWidth: 700, MinHeight: 480,
		StateKey: "settings-v2", Content: ui.View(a.settingsWindowView),
		// Windows needs a material at creation to allow enabling it later.
		Vibrancy: mygo.VibrancySidebar,
	}))
	a.setWin = w
	a.applySettingsMaterial()
	w.OnClosed(func() {
		if a.setWin == w {
			a.setWin = nil
			a.settings.confirm = nil
		}
	})
	w.Show()
	w.Focus()
}

func (a *workspace) settingsWindowView() {
	ui.Watch(a.settings.toast.Get, func(message, _ string) {
		if message != "" {
			ui.Current().Toast(message)
			a.settings.toast.Set("")
		}
	})
	ui.Effect(func() {
		cfg := a.cfg.Get()
		_ = ui.Untrack(func() bool { a.applyTheme(cfg); return true })
	})
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.settingsView()
	})
}

const settingsSearchH = 28

func (a *workspace) settingsView() {
	pal := paletteFor()
	ui.Shortcut(ui.Cmd, ui.KeyF, func() { a.settings.searchRef.Focus() })
	active := ui.NewMemo(func() string {
		if strings.TrimSpace(a.settings.query.Get()) != "" {
			return "search"
		}
		return a.settings.page.Get()
	})
	row := ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Align(s.Stretch))
	settingsFrameMaterial(pal)
	windowDragStrip()
	row.Children(func() {
		top := float32(topBar)
		if ownControls {
			top = barMid - settingsSearchH/2
		}
		ui.Column().Style(s.Width(200), s.NoShrink(true), s.Padding(top, 10, 8, 10), s.Gap(5)).Children(func() {
			if !ownControls {
				ui.Row().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(barMid), s.Padding(0, 0, 0, 0)).DragWindow().PassThrough(true)
			}
			a.settingsSearch(pal)
			ui.Column().Style(s.Gap(5), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
				for _, p := range settingsPages {
					a.settingsNav(pal, p, active.Get)
				}
			})
			ui.Spacer()
			ui.Box().Style(s.Height(1), s.NoShrink(true), s.Margin(2, 8), s.Background(pal.divider))
			link := ui.ButtonBase().Key("open-data").Label(a.tr("打开数据目录")).Tooltip(a.root).Style(
				s.Padding(6, 10), s.Gap(6), s.Radius(7), s.Align(s.Center), s.TextColor(pal.textMuted),
				s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)), s.Pressed(s.Background(pal.rowPressed)),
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
			ui.Row().Style(s.NoShrink(true), s.Height(headerH), s.Align(s.Center), s.Padding(0, headerRight, 0, pageInset)).DragWindow().Children(func() {
				ui.Spacer()
				a.windowControls(pal, a.setWin)
			})
			pageBody(settingsMaxWidth, active.Get, settingsBackward, func(id string) {
				sc := a.settings.scrolls.forPage(id)
				scrollArea("page-"+id, sc, func() {
					ui.Column().Style(s.Gap(22)).Children(func() {
						switch id {
						case "search":
							ui.Watch(a.settings.query.Get, func(_, _ string) { sc.ScrollTo(0, 0) })
							ui.Dynamic(func() {
								a.settingsSearchResultsBody(pal, strings.TrimSpace(a.settings.query.Get()))
							})
						case "system-proxy":
							a.systemProxyPage(pal)
						case "tun":
							a.tunnelPage(pal)
						case "kernel":
							ui.Dynamic(func() { a.settingsServicePage(pal) })
						case "controller":
							a.controllerPage(pal)
						case "startup":
							a.settingsStartupPage(pal)
						case "appearance":
							a.appearancePage(pal)
						case "about":
							a.settingsAboutPage(pal)
						}
					})
				})
			})
		})
	})
	confirmDialog(pal, &a.settings.confirm)
}

func settingsBackward(next, prev string) bool {
	// Search sits above the page list, at index -1.
	index := func(id string) int {
		return slices.IndexFunc(settingsPages, func(p settingsPage) bool { return p.id == id })
	}
	return index(next) < index(prev)
}

func pageID(title string) string {
	for _, p := range settingsPages {
		if p.title == title || p.id == title {
			return p.id
		}
	}
	return settingsPages[0].id
}

func (a *workspace) settingsSearch(pal *palette) {
	input := a.searchInput(pal, "search", a.settings.query, a.tr("搜索设置"), nil, settingsSearchH, nil)
	input.Ref(&a.settings.searchRef)
}

func (a *workspace) settingsNav(pal *palette, p settingsPage, active func() string) {
	item := ui.ButtonBase().Key(p.id).Label(a.tr(p.title)).Style(navRow(pal), s.TextColor(pal.text))
	item.OnClick(func() { a.settings.selectPage(p.id) })
	item.Children(func() {
		navSelection(pal, func() bool { return active() == p.id })
		ui.Icon(p.icon).Style(s.Width(16), s.Height(16), s.NoShrink(true))
		ui.Text(a.tr(p.title)).Style(s.FontSize(fontPx(13.5)), s.MinWidth(0), s.Ellipsis("…"), s.SingleLine(true)).TooltipTruncated()
	})
}
