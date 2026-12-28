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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// Both windows share the native title bar centre line.
	barMid           = 30
	topBar           = 2 * barMid
	headerH          = topBar - 2*paneInset
	headerRight      = dashboard.HeaderInset
	pageInset        = dashboard.PageInset
	pageMaxWidth     = dashboard.PageMaxWidth
	settingsMaxWidth = 920
	rowH             = 34
)

func (a *workspace) dashboardView() {
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.openSettings("") })
	a.watchServiceChecks(a.lookupExit)
	a.watchDisplaySettings()
	a.watchNotices()
	a.bindWindowTheme()
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.mountDashboard()
	})
}

func (a *workspace) watchNotices() {
	ui.Watch(a.notice.Get, func(notice, _ string) {
		if notice != "" {
			ui.OnCleanup(ui.Current().After(4*time.Second, func() { a.notice.Set("") }))
		}
	})
}

// Dashboard owns the pane, navigation, scrolling and inspectors for every
// host. Browser sessions can come and go without remounting the header or
// the host's configuration. Only platform actions and settings are supplied.
type Dashboard struct {
	Page          *Signal[string]
	Tr            func(string) string
	Home          func()
	HomeTools     func(ui.Reader[dashboard.Layout])
	Profiles      func() dashboard.Profiles
	Overrides     func()
	ShowLogs      func() bool
	ProfileTools  func(ui.Reader[dashboard.Layout])
	OverrideTools func(ui.Reader[dashboard.Layout])

	native        *workspace
	Browser       func() *Browser
	Problem       func() (message string, dismiss func())
	Settings      func()
	SettingsRight func()
	Offline       func(string)
}

func (d Dashboard) Mount() ui.Element {
	pal := paletteFor()
	active := ui.NewMemo(func() *workspace {
		if d.native != nil {
			return d.native
		}
		if b := d.Browser(); b != nil {
			return b.a
		}
		return nil
	})
	selected := ui.NewSignal[*panel.RuleRow](nil)
	panes := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	if d.native != nil {
		windowDragStrip()
	} else {
		panes.Style(style.Background(pal.frame))
	}
	panes.Children(func() {
		windowPane(pal).Style(style.MarginLeft(paneGap), style.Basis(0)).Children(func() {
			d.header(pal, active)
			ui.DynamicOn(active.Get, func(a *workspace) {
				if a != nil && a.browser != nil {
					ui.OnCleanup(func() { selected.Set(nil) })
					a.watchBrowser()
				}
				d.dashboardFeedback(pal, a)
				d.body(pal, a, selected)
			})
		})
		ui.DynamicOn(active.Get, func(a *workspace) {
			if a != nil {
				a.rulePanel(pal, selected)
				a.connectionPanel(pal)
				if a.browser != nil {
					ui.Dynamic(func() { _ = a.rev.Get(); a.confirmDialog(pal, &a.confirm) })
				}
			}
		})
	})
	return panes
}

// Use a single overlay even before the controller has connected. A host
// failure takes precedence over job feedback and connection freshness.
func (d *Dashboard) dashboardFeedback(pal *palette, a *workspace) {
	var stale *Signal[string]
	if a != nil && a.browser != nil {
		// Dismissing the warning must not unlock actions on stale connections.
		stale = NewSignal("")
		ui.Watch(a.browser.stale.Get, func(message, _ string) { stale.Set(message) })
	}
	ui.Dynamic(func() {
		if a != nil && a.browser == nil && (a.profileDialogOpen.Get() ||
			a.overrideDialogOpen != nil && a.overrideDialogOpen.Get()) {
			return
		}
		var message string
		var dismiss func()
		label, dot := "关闭", pal.danger
		if d.Problem != nil {
			message, dismiss = d.Problem()
		}
		if message == "" && a != nil {
			var danger bool
			message, danger, label, dismiss = a.feedbackMessage(^taskScope(0))
			if !danger {
				dot = pal.textMuted
			}
		}
		if message == "" && stale != nil {
			message, label, dot = stale.Get(), "关闭", pal.attention
			dismiss = func() { stale.Set("") }
		}
		var update string
		if message == "" && a != nil && a.updateAvailable != nil {
			update = a.updateAvailable.Get()
		}
		if message == "" && update == "" {
			return
		}
		ui.Row().Style(style.Position(style.Absolute), style.Bottom(pageInset), style.Left(pageInset), style.Right(pageInset), style.Justify(style.Center), style.ZIndex(2)).Children(func() {
			if update != "" {
				floating(ui.Row().Style(style.Align(style.Center), style.Padding(4, 8), style.Gap(8), style.Radius(16)), pal).Children(func() {
					ui.Text(a.tr("发现新版本") + " · " + update).Style(style.FontSize(fontPx(13)), style.TextColor(pal.text))
					actionBtn("view-update", a.tr("查看更新"), pal).OnClick(func() {
						a.updateAvailable.Set("")
						a.openSettings("about")
					})
					roundButton(pal, "dismiss-update", a.tr("关闭")).Children(func() {
						ui.Icon(closeIcon).Style(style.Width(12), style.Height(12))
					}).OnClick(func() { a.updateAvailable.Set("") })
				})
				return
			}
			feedbackBubble(pal, message, dot, d.Tr(label), dismiss)
		})
	})
}

func (d *Dashboard) body(pal *palette, a *workspace, selected *Signal[*panel.RuleRow]) {
	scrolls := new(pageScrolls)
	location := func() dashboardLocation { return dashboardLocation{page: d.Page.Get()} }
	if a != nil {
		scrolls, location = &a.scrolls, a.dashboardLocation
	}
	pageBody(pageMaxWidth, location, dashboardBackward, func(loc dashboardLocation) {
		if a != nil && a.monitorPage(pal, loc, selected) {
			return
		}
		switch {
		case loc.page == "首页":
			pageScrollView("home", scrolls.forPage("home"), d.Home)
		case loc.page == "覆写" && d.Overrides != nil:
			scrollArea("overrides", scrolls.forPage("overrides"), d.Overrides)
		case loc.page == "配置" && d.Profiles != nil:
			profiles := d.Profiles()
			profiles.Width = dashboard.ContentWidth
			profiles.Scroll = func(render func()) { scrollArea("profiles", scrolls.forPage("profiles"), render) }
			profiles.Render(dashboard.Colors(pal.dark))
		case d.Offline != nil && loc.page != "设置":
			d.Offline(loc.page)
		case loc.page == "设置" && d.Settings != nil:
			ui.DynamicOn(func() bool {
				return d.SettingsRight != nil && browserColumnsFit(dashboard.PaneWidth())
			}, func(split bool) {
				if !split {
					scrollArea("settings", scrolls.forPage("settings"), func() {
						ui.Column().Style(style.Gap(14)).Children(func() {
							d.Settings()
							if d.SettingsRight != nil {
								d.SettingsRight()
							}
						})
					})
					return
				}
				column := func(key string, content func()) {
					ui.Column().Style(style.Grow(1), style.Basis(0), style.MinWidth(0), style.MinHeight(0)).Children(func() {
						pageScrollView(key, scrolls.forPage(key), func() {
							ui.Column().Style(style.Width(style.Fill), style.PaddingBottom(pageInset)).Children(content)
						})
					})
				}
				ui.Row().Style(style.Grow(1), style.MinHeight(0), style.Padding(0, pageInset), style.Gap(pageInset), style.Align(style.Stretch)).Children(func() {
					column("settings", d.Settings)
					column("settings-right", d.SettingsRight)
				})
			})
		}
	})
}

func (a *workspace) mountDashboard() {
	pal := paletteFor()
	d := Dashboard{
		native: a, Page: a.page, Tr: a.tr, Home: a.home(pal),
		HomeTools:    func(layout ui.Reader[dashboardLayout]) { a.homeToolbar(pal, layout) },
		Profiles:     func() dashboard.Profiles { return a.profiles(pal) },
		ProfileTools: func(layout ui.Reader[dashboardLayout]) { a.profileToolbar(pal, layout) },
		Overrides:    func() { a.overrideLibraryPage(dashboard.Colors(pal.dark)) },
		ShowLogs:     func() bool { return a.cfg.Get().ShowLogs },
	}
	panes := d.Mount()
	panes.OnFileDrop(func(files []string) {
		if len(files) > 0 {
			a.update(func() { a.importPath(files[0]) })
		}
	})
	a.mainControls(pal)
	a.profileEditDialog(pal)
	a.overrideBindingDialog(pal)
	if a.confirm != nil {
		a.confirmDialog(pal, &a.confirm)
	}
}

// Use the current window size even on the first frame of a resize.
func (a *workspace) paneWidth() float32 {
	return dashboard.PaneWidth()
}

type dashboardLocation struct {
	page string
	tab  int
}

func dashboardBackward(next, prev dashboardLocation) bool {
	if next.page == prev.page {
		return next.tab < prev.tab
	}
	// Preserve the arrow's direction when stepping across the ends of the list.
	delta := mainPageIndex(next.page) - mainPageIndex(prev.page)
	return delta == len(mainPages)-1 || (delta < 0 && delta != 1-len(mainPages))
}

func (a *workspace) dashboardLocation() dashboardLocation {
	loc := dashboardLocation{page: a.page.Get()}
	switch loc.page {
	case "规则":
		loc.tab = a.ruleKind.Get()
	case "连接":
		loc.tab = a.connKind.Get()
	case "日志":
		loc.tab = a.logsSource.Get()
	}
	return loc
}

// Capture the exact job shown. A late click must never cancel its successor.
func (a *workspace) feedbackMessage(scope taskScope) (message string, danger bool, label string, dismiss func()) {
	if problem := a.problem.Get(); problem != "" {
		return a.tr(problem), true, "关闭", func() {
			if a.problem.Peek() == problem {
				a.problem.Set("")
			}
		}
	}
	jobs := a.jobs.Get()
	for i := len(jobs) - 1; i >= 0; i-- {
		j := jobs[i]
		if j.scope&scope == 0 {
			continue
		}
		if j.failure != "" {
			return a.tr(j.title) + " · " + a.tr(j.failure), true, "关闭", func() { a.removeJob(j) }
		}
		if progress := j.progress.Get(); progress != "" {
			return a.tr(progress) + "…", false, "取消", func() { a.cancelJob(j) }
		}
	}
	if scope != draftTask {
		if notice := a.notice.Get(); notice != "" {
			return a.tr(notice), false, "关闭", func() {
				if a.notice.Peek() == notice {
					a.notice.Set("")
				}
			}
		}
	}
	return "", false, "", nil
}

func (a *workspace) feedback(pal *palette, message string, danger bool, label string, dismiss func()) {
	dot := pal.textMuted
	if danger {
		dot = pal.danger
	}
	feedbackBubble(pal, message, dot, a.tr(label), dismiss)
}

func feedbackBubble(pal *palette, message string, dot style.Color, label string, dismiss func()) {
	h := max(26, fontPx(20)+6)
	width := func() float32 { return min(420, dashboard.ContentWidth()) }
	floating(ui.Row().Style(style.MinHeight(h), style.Padding(4, 4, 4, 10), style.MaxWidth(width), style.Radius(h/2), style.TextColor(pal.text), style.Align(style.Center), style.Gap(6)), pal).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot), style.NoShrink(true))
		ui.Text(message).Style(style.FontSize(fontPx(12)), style.TextColor(pal.textMuted), style.MaxLines(5), style.Ellipsis("…"), style.MinWidth(0)).TooltipTruncated()
		closeBtn := roundButton(pal, "feedback-close", label).Style(style.Width(18), style.Height(18), style.Radius(9), style.NoShrink(true))
		closeBtn.Children(func() { ui.Icon(closeIcon).Style(style.Width(11), style.Height(11)) })
		closeBtn.OnClick(dismiss)
	})
}

func (a *workspace) status() string {
	if a.remote.Get() {
		return "外部控制器"
	}
	st := a.local.Get()
	return string(st.Phase)
}

func (a *workspace) monitorPage(pal *palette, loc dashboardLocation, selectedRule *ui.Signal[*panel.RuleRow]) bool {
	switch loc.page {
	case "代理":
		a.proxies(pal)
	case "资源":
		a.resourcesPage(pal)
	case "规则":
		a.rulesPage(pal, loc.tab, selectedRule)
	case "连接":
		a.connections(pal, loc.tab)
	case "日志":
		a.logsPage(pal, loc.tab)
	default:
		return false
	}
	return true
}
