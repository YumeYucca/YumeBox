// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

const (
	barMid  = 30
	topBar  = 2 * barMid
	headerH = 2 * (barMid - cardGap)
	cardGap = 8
)

func (a *workspace) dashboardView() {
	a.applyTheme(a.cfg.Get())
	a.mountDashboard()
	a.addProfileDrawer()
	a.profileDetailDrawer()
	a.profileInfoDialog()
}

func (a *workspace) mountDashboard() {
	c := appCtx
	pal := paletteFor()
	page := a.page.Get()
	width, _ := c.Size()
	compact := width < 760
	inset := float32(24)
	if compact {
		inset = 16
	}
	backdrop(pal)
	root := ui.Row(appCtx).FillWidth().FillHeight().AlignItems(ui.Stretch)
	root.Children(func() {
		if compact {
			a.mainSidebar(pal, page, true)
		} else {
			ui.Column(appCtx).Width(a.sidebarWidth).Shrink(0).Children(func() {
				a.mainSidebar(pal, page, false)
			})
		}
		ui.Column(appCtx).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, 0).Children(func() {
			windowPane(pal).Children(func() {
				a.mainWindowBar(pal, inset)
				contentColumn(1120).Grow(1).MinHeight(0).Padding(16, inset, 28, inset).Gap(workspaceCardGap).Children(func() {
					switch page {
					case "首页":
						a.overview(pal)
					case "代理":
						a.proxies(pal)
					case "配置":
						a.profiles(pal)
					case "外部资源", "运行日志", "连接":
						a.resourcesPage(pal, page)
					default:
						a.overview(pal)
					}
				})
			})
		})
		if !compact {
			a.sidebarResizeHandle()
		}
	})
	if !compact {
		a.syncSidebarPreference()
	}
	if files := root.DroppedFiles(); len(files) > 0 {
		a.update(func() { a.importPath(files[0]) })
	}
	if notice := a.notice.Get(); notice != "" {
		if notice != a.shownNotice {
			a.shownNotice, a.notifyAt = notice, time.Now()
		}
		left := 4*time.Second - time.Since(a.notifyAt)
		if left <= 0 {
			a.update(func() { a.notice.Set("") })
		} else {
			c.After(left)
		}
	} else {
		a.shownNotice = ""
	}
	if a.confirm != nil {
		confirmDialog(pal, &a.confirm)
	}
}

func contentColumn(maxWidth float32) ui.Element {
	return ui.Column(appCtx).FillWidth().MaxWidth(maxWidth).MinWidth(0).AlignSelf(ui.Center)
}

func (a *workspace) mainWindowBar(pal *palette, inset float32) {
	ui.Row(appCtx).Height(headerH).Shrink(0).Padding(0, 10, 0, inset).Gap(8).AlignItems(ui.Center).DragWindow().Children(func() {
		a.feedback(pal)
		ui.Spacer(appCtx)
		if !a.restartAt.IsZero() && !a.busy.Get() {
			if actionBtn("cancel-retry", a.tr("取消"), pal).Clicked() {
				a.stop()
			}
		} else if a.page.Get() == "代理" {
			a.proxyToolbar(pal)
		}
		a.windowControls(pal, a.win)
	})
}

func (a *workspace) mainSidebar(pal *palette, page string, compact bool) {
	top := float32(8)
	if !ownControls {
		top = topBar
	}
	col := ui.Column(appCtx).FillHeight().Shrink(0).Padding(top, 8, 8, 8).Gap(8)
	if compact {
		col.Width(56)
	} else {
		col.FillWidth()
	}
	col.Children(func() {
		a.sidebarBrand(pal, compact)
		ui.Column(appCtx).Grow(1).MinHeight(0).Gap(6).Children(func() {
			for i, group := range sidebarGroups {
				if i > 0 {
					ui.Box(appCtx).Height(1).Shrink(0).Margin(2, 8).Background(pal.divider)
				}
				items := make([]display.ListItem, 0, len(group))
				for _, dest := range group {
					label := a.tr(dest.title)
					if compact {
						label = ""
					}
					items = append(items, display.ListItem{Key: dest.title, Label: label, Icon: dest.icon})
				}
				appCtx.Key("nav-group-" + group[0].title)
				clicked := display.List(appCtx, display.ListProps{
					Items: items, Active: page, Variant: display.ListBorderless, Compact: true,
				})
				if clicked != "" {
					a.navigate(clicked)
				}
			}
		})
		settingsLabel := a.tr("设置")
		if compact {
			settingsLabel = ""
		}
		ui.Box(appCtx).Height(1).Shrink(0).Margin(2, 8).Background(pal.divider)
		appCtx.Key("main-footer")
		clicked := display.List(appCtx, display.ListProps{
			Items:   []display.ListItem{{Key: "设置", Label: settingsLabel, Icon: gearIcon}},
			Variant: display.ListBorderless, Compact: true,
		})
		if clicked != "" {
			a.navigate(clicked)
		}
	})
}

func (a *workspace) sidebarResizeHandle() {
	appCtx.Key("resize-sidebar")
	handle := ui.ButtonBase(appCtx).Absolute().Top(0).Bottom(0).Left(a.sidebarWidth - 4).Width(8).
		Background(ui.Transparent).Cursor(ui.CursorResizeColumn).Label(a.tr("调整侧栏宽度"))
	if dx, _, held := handle.Dragged(); held && dx != 0 {
		a.sidebarWidth = min(max(a.sidebarWidth+dx, model.MinSidebarWidth), model.MaxSidebarWidth)
	}
	if handle.DoubleClicked() {
		a.sidebarWidth = model.DefaultSidebarWidth
	}
}

func (a *workspace) sidebarBrand(pal *palette, compact bool) {
	row := ui.Row(appCtx).Height(48).Shrink(0).Margin(0, 0, 8, 0).AlignItems(ui.Center).Justify(ui.Center).DragWindow()
	row.Children(func() {
		if compact {
			ui.Image(appCtx, icon).Width(24).Height(24).Label("YumeBox").PassThrough()
			return
		}
		wordmark := wordmarkLight
		if pal.dark {
			wordmark = wordmarkDark
		}
		ui.Image(appCtx, wordmark).Width(120).Height(40).Label("YumeBox").PassThrough()
	})
}

func (a *workspace) feedback(pal *palette) {
	problem, task, notice := a.problem.Get(), a.task.Get(), a.notice.Get()
	if problem == "" && task == "" && notice == "" {
		return
	}
	message, tone := a.tr(notice), display.TextSecondary
	if problem != "" {
		message, tone = a.tr(problem), display.TextDanger
	} else if task != "" {
		message, tone = a.tr(task)+"…", display.TextDefault
	}
	ui.Row(appCtx).Height(30).MinWidth(0).MaxWidth(340).Padding(0, 4, 0, 9).Radius(8).Gap(6).
		AlignItems(ui.Center).Background(pal.chip).Children(func() {
		display.Text(appCtx, message, display.TextProps{Type: tone, FontSize: fontPx(13), Rows: 1}).
			MinWidth(0).Tooltip(message)
		label := a.tr("关闭")
		if a.busy.Get() {
			label = a.tr("取消")
		}
		btn := action.ActionIcon(appCtx, symbols["x"], action.ActionIconProps{
			Size: theme.Small, BlockSize: 24, GlyphSize: 14, Title: label,
		})
		if btn.Clicked() {
			if a.busy.Peek() {
				if a.cancel != nil {
					a.cancel()
				}
				return
			}
			a.problem.Set("")
			a.notice.Set("")
		}
	})
}

func (a *workspace) status() string {
	if a.remote.Get() {
		return "外部控制器"
	}
	st := a.local.Get()
	return string(st.Phase)
}
