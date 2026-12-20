// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/backup"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
)

type settingsWindowState struct {
	page          string
	query         string
	searchRef     ui.Handle
	scrolls       map[string]*ui.ScrollState
	confirm       *confirmation
	network       *networkSettingsDraft
	appearance    *appearanceDraft
	backupPending *backup.Bundle
	toast         string
}

func (a *workspace) openSettings(page string) {
	if page != "" {
		a.settings.page = page
	}
	if a.settings.page == "" {
		a.settings.page = "网络与运行"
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
	w := mygo.NewWindow(framed(mygo.WindowOptions{
		Title: a.tr("设置"), Width: 820, Height: 620, MinWidth: 700, MinHeight: 480,
		StateKey: "settings", Content: ui.View(a.settingsView),
	}))
	a.setWin = w
	w.OnClosed(func() {
		if a.setWin == w {
			a.setWin = nil
		}
		a.settings.query = ""
		a.settings.confirm = nil
	})
	w.Show()
	w.Focus()
}

func (a *workspace) settingsView(c *ui.Context) {
	cfg := a.cfg.Peek()
	a.applyTheme(c, cfg)
	pal := paletteFor(c)
	if a.settings.toast != "" {
		c.Toast(a.settings.toast)
		a.settings.toast = ""
	}
	c.OnShortcut(ui.Cmd, ui.KeyF, func() { a.settings.searchRef.Focus(c) })
	row := ui.Row(c).Fill().AlignItems(ui.Stretch)
	a.backdrop(c, cfg, pal, row)
	query := strings.TrimSpace(a.settings.query)
	row.Children(func() {
		top := float32(topBar)
		if ownControls {
			top = barMid - (controlH+2)/2
		}
		ui.Column(c).Width(212).Shrink(0).Background(pal.card).Padding(top, 10, 12, 10).Gap(2).DragWindow().Children(func() {
			a.settingsSearch(c, pal)
			shown := 0
			for _, p := range settingsPages {
				if query != "" && !containsFold(a.tr(p.title)+" "+p.keywords, query) {
					continue
				}
				a.settingsNav(c, pal, p)
				shown++
			}
			if shown == 0 {
				ui.Text(c, a.tr("无结果")).FontSize(13).TextColor(pal.textFaint).Padding(8, 10)
			}
			ui.Spacer(c)
			link := ui.ButtonBase(c.Key("open-data")).Padding(6, 10).Gap(6).Radius(7).AlignItems(ui.Center).Label(a.tr("打开数据目录"))
			fg := pal.textMuted
			if link.Hovered() {
				fg = pal.text
				link.Background(pal.rowHover)
			}
			link.TextColor(fg).Tooltip(a.root).Children(func() {
				ui.Icon(c, folderIcon).Size(13, 13)
				ui.Text(c, a.tr("打开数据目录")).FontSize(12.5).SingleLine()
			})
			if link.Clicked() {
				mygo.Shell.OpenPath(a.root)
			}
		})
		ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
			card := panedNoLeft(ui.Column(c).Grow(1).MinHeight(0).Radius(0, 14, 14, 0).Background(pal.card), pal).Clip()
			card.Children(func() {
				page := a.settingsPage(pageID(a.settings.page))
				if a.settings.scrolls == nil {
					a.settings.scrolls = map[string]*ui.ScrollState{}
				}
				sc := a.settings.scrolls[page.id]
				if sc == nil {
					sc = &ui.ScrollState{}
					a.settings.scrolls[page.id] = sc
				}
				box := ui.Box(c.Key("page")).Grow(1).MinHeight(0)
				_, py, over := box.PointerPosition()
				edgeOn := sc.Y > 0.5 || over && py < headerH
				box.Children(func() {
					ui.Scroll(c.Key("page-"+page.id)).Fill().Padding(headerH+16, 24, 28, 24).
						ScrollbarInsets(headerH, 0, 0, 0).TrackScroll(sc).Children(func() {
						ui.Column(c).Gap(22).MaxWidth(620).Children(func() {
							switch page.id {
							case "network":
								a.renderNetwork(c, pal)
							case "appearance":
								a.appearancePage(c, pal)
							case "kernels":
								a.kernelPage(c, pal)
							case "controller":
								a.settingsExternalPage(c, pal)
							case "backup":
								a.backupPage(c, pal)
							case "about":
								a.settingsAboutPage(c, pal)
							}
						})
					})
					edge := ui.Box(c.Key("edge")).Absolute().Top(0).Left(0).Right(0).Height(headerH).PassThrough().
						Material(glass.ScrollEdge{Hard: true, Background: pal.card})
					edge.Opacity(edge.Animate("on", b2f(edgeOn), 160*time.Millisecond))
					ui.Row(c).Absolute().Top(0).Left(0).Right(0).Height(headerH).AlignItems(ui.Center).
						Padding(0, 10, 0, 24).DragWindow().Children(func() {
						ui.Text(c, a.tr(page.title)).FontSize(15).FontWeight(650).TextColor(pal.text)
						ui.Spacer(c)
						a.windowControls(c, pal, a.setWin)
					})
				})
			})
		})
	})
	if a.settings.confirm != nil {
		confirmDialog(c, pal, &a.settings.confirm)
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

func (a *workspace) settingsSearch(c *ui.Context, pal *palette) {
	var in ui.Element
	frame := ui.Row(c.Key("search")).Cursor(ui.CursorText).Margin(0, 0, 10, 0)
	frame.Children(func() {
		ui.Icon(c, searchIcon).Size(13, 13).TextColor(pal.textFaint).Shrink(0)
		in = ui.TextInputBase(c.Key("in"), &a.settings.query).Bind(&a.settings.searchRef).Grow(1).MinWidth(0).
			AlignSelf(ui.Stretch).FontSize(13).Placeholder(a.tr("搜索设置")).Label(a.tr("搜索设置"))
		in.OnShortcut(0, ui.KeyEscape, func() { a.settings.query = "" })
		if a.settings.query != "" {
			x := ui.ButtonBase(c.Key("clear")).Size(16, 16).Radius(8).Center().Shrink(0).Label(a.tr("清空搜索")).
				Background(pal.textFaint.Alpha(0.55)).TextColor(pal.card)
			if x.Hovered() {
				x.Background(pal.textMuted)
			}
			x.Children(func() { ui.Icon(c, closeIcon).Size(8, 8) })
			if x.Clicked() {
				a.settings.query = ""
				a.settings.searchRef.Focus(c)
			}
		}
	})
	field(c, frame, in.Focused(), pal)
}

func (a *workspace) settingsNav(c *ui.Context, pal *palette, p settingsPage) {
	sel := pageID(a.settings.page) == p.id
	item := ui.Row(c.Key(p.id)).Height(32).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8)
	if pal.dark {
		item.Border(1, ui.Transparent) // room for the chosen item's edge
	}
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.rowSelected
		chosen(item, pal)
	case item.Hovered():
		bg = pal.rowHover
	}
	item.Background(item.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (item.Pressed() || item.Clicked()) && !sel {
		a.settings.page = p.title
	}
	item.Children(func() {
		ic := ui.Icon(c, p.icon).Size(15, 15).TextColor(pal.textMuted)
		if sel {
			ic.TextColor(pal.accent)
		}
		ui.Text(c, a.tr(p.title)).FontSize(13.5).TextColor(pal.text).SingleLine()
	})
}
