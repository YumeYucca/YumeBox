// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox/internal/backup"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	"github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type settingsWindowState struct {
	page           string
	query          string
	querySig       *Signal[string]
	lastQuery      string
	searchRef      ui.Ref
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
		a.settings.querySig = NewSignal(a.settings.query)
	}
	w := mygo.NewWindow(framed(mygo.WindowOptions{
		Title: a.tr("设置"), Width: 800, Height: 515, MinWidth: 700, MinHeight: 480,
		StateKey: "settings-v2", Content: appView(a.settingsWindowView),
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
	a.applyTheme(a.cfg.Get())
	if a.settings.querySig != nil {
		a.settings.query = a.settings.querySig.Get()
	}
	a.settingsView()
}

const (
	settingsSearchH      = 32
	settingsSidebarWidth = 200
)

func (a *workspace) settingsView() {
	c := appCtx
	pal := paletteFor()
	if a.settings.toast != "" {
		feedback.ShowToast(c, feedback.ToastProps{Title: a.settings.toast, Type: feedback.ToastSuccess})
		a.settings.toast = ""
	}
	row := ui.Row(appCtx).FillWidth().FillHeight().AlignItems(ui.Stretch)
	backdrop(pal)
	row.Children(func() {
		top := float32(topBar)
		if ownControls {
			top = barMid - settingsSearchH/2
		}
		ui.Column(appCtx).Width(settingsSidebarWidth).FillHeight().Shrink(0).Padding(top, 8, 8, 8).Gap(8).DragWindow().Children(func() {
			a.settingsSearch(pal)
			ui.Column(appCtx).Grow(1).MinHeight(0).Children(func() {
				a.settingsNav(pal)
			})
			a.settingsFooterNav(pal)
		})
		ui.Column(appCtx).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
			card := windowPane(pal)
			card.Children(func() {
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
					sc = &ui.ScrollState{}
					a.settings.scrolls[scrollKey] = sc
				}
				groups := a.settingsSearchResults(query)
				if query != "" && len(groups) == 0 {
					ui.Column(appCtx).FillWidth().FillHeight().Padding(headerH, 0, 0, 0).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						a.emptyState(pal, pal.card, "settings-search", a.tr("无结果"), a.tr("换个关键词试试"))
					})
				} else {
					scrollArea("page-"+scrollKey, sc, func() {
						ui.Column(appCtx).FillWidth().Padding(headerH+16, 24, 28, 24).Children(func() {
							ui.Column(appCtx).FillWidth().Gap(22).MaxWidth(620).AlignSelf(ui.Center).Children(func() {
								if query != "" {
									a.settingsSearchResultsBody(pal, groups)
									return
								}
								switch page.id {
								case "network":
									a.settingsNetworkPage(pal)
								case "sysproxy":
									a.settingsProxyPage(pal)
								case "tun":
									a.settingsTunPage(pal)
								case "service":
									a.settingsServicePage(pal)
								case "controller":
									a.controllerPage(pal)
								case "startup":
									a.settingsStartupPage(pal)
								case "appearance":
									a.appearancePage(pal)
								case "fonts":
									a.fontsPage(pal)
								case "backup":
									a.backupPage(pal)
								case "about":
									a.settingsAboutPage(pal)
								default:
									a.settingsNetworkPage(pal)
								}
							})
						})
					}).Grow(1).MinHeight(0)
				}
				var edgeOpacity float32
				if sc.Y > 0.5 {
					edgeOpacity = 1
				}
				ui.Box(appCtx).Key("edge").Absolute().Top(0).Left(0).Right(0).Height(headerH).Background(pal.card).Opacity(edgeOpacity).PassThrough()
				ui.Row(appCtx).Absolute().Top(0).Left(0).Right(0).Height(headerH).AlignItems(ui.Center).Padding(0, 10, 0, 24).DragWindow().Children(func() {
					ui.Spacer(appCtx)
					a.windowControls(pal, a.setWin)
				})
			})
		})
	})
	feedback.ToastHost(c, feedback.ToastHostProps{Placement: feedback.ToastBottomRight})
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
		query = NewSignal(a.settings.query)
		a.settings.querySig = query
	}
	ui.Column(appCtx).AlignSelf(ui.Stretch).AlignItems(ui.Stretch).Children(func() {
		appCtx.Key("settings-search")
		inp := field.SearchBar(appCtx, query.Ptr(), field.SearchBarProps{
			Placeholder: a.tr("搜索设置"), ShortKey: "mod+f", Size: theme.Middle, Variant: field.InputFilled,
		})
		inp.Ref(&a.settings.searchRef)
		inp.Label(a.tr("搜索设置"))
		inp.OnTextKey(func(k ui.TextKey) bool {
			if k.Key == ui.KeyEscape {
				query.Set("")
				return true
			}
			return false
		})
	})
}

func (a *workspace) settingsNav(pal *palette) {
	items := make([]display.ListItem, 0, len(settingsPages))
	for _, p := range settingsPages {
		items = append(items, display.ListItem{Key: p.id, Label: a.tr(p.title), Icon: p.icon})
	}
	active := ""
	if strings.TrimSpace(a.settings.query) == "" {
		active = pageID(a.settings.page)
	}
	appCtx.Key("settings-nav")
	clicked := display.List(appCtx, display.ListProps{
		Items: items, Active: active, Variant: display.ListBorderless, Compact: true,
	})
	if clicked == "" {
		return
	}
	a.settings.page = clicked
	a.settings.query = ""
	if a.settings.querySig != nil {
		a.settings.querySig.Set("")
	}
	a.settings.lastQuery = ""
	a.settings.scrolls["search"] = nil
	if sc := a.settings.scrolls[clicked]; sc != nil {
		sc.ScrollTo(0, 0, ui.Smooth)
	}
}

func (a *workspace) settingsFooterNav(pal *palette) {
	ui.Box(appCtx).Height(1).Shrink(0).Margin(2, 8).Background(pal.divider)
	appCtx.Key("settings-footer")
	clicked := display.List(appCtx, display.ListProps{
		Items: []display.ListItem{
			{Key: "open-data", Label: a.tr("打开数据目录"), Icon: folderIcon},
		},
		Variant: display.ListBorderless, Compact: true,
	})
	if clicked == "open-data" {
		a.after(0, func() { mygo.Shell.OpenPath(a.root) })
	}
}
