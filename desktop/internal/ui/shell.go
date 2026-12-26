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

	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// Both windows share the native title bar centre line.
	barMid           = 30
	topBar           = 2 * barMid
	headerH          = topBar - 2*paneInset
	headerRight      = 14
	pageInset        = 18
	pageMaxWidth     = 1200
	settingsMaxWidth = 920
	rowH             = 34
)

func (a *workspace) dashboardView() {
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.openSettings("") })
	a.watchServiceChecks(a.lookupExit)
	a.watchDisplaySettings()
	ui.Watch(a.notice.Get, func(notice, _ string) {
		if notice != "" {
			ui.OnCleanup(ui.Current().After(4*time.Second, func() { a.notice.Set("") }))
		}
	})
	a.bindWindowTheme()
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.mountDashboard()
	})
}

func (a *workspace) mountDashboard() {
	pal := paletteFor()
	home := a.home(pal)
	selectedRule := ui.NewSignal[*panel.RuleRow](nil)
	panes := ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill))
	windowDragStrip()
	panes.Children(func() {
		windowPane(pal).Style(style.MarginLeft(paneGap), style.Basis(0)).Children(func() {
			layout := a.dashboardLayout()
			a.mainHeader(pal, layout)
			ui.Dynamic(func() {
				message, danger, label, dismiss := a.feedbackMessage(^taskScope(0))
				if a.profileDialogOpen.Get() || message == "" {
					return
				}
				// Progress and notices must not move the rows under the pointer.
				ui.Row().Style(style.Position(style.Absolute), style.Bottom(18), style.Left(18), style.Right(18), style.Justify(style.Center), style.ZIndex(2)).Children(func() { a.feedback(pal, message, danger, label, dismiss) })
			})
			pageBody(pageMaxWidth, a.dashboardLocation, dashboardBackward, func(loc dashboardLocation) {
				if !a.monitorPage(pal, loc, selectedRule) {
					if loc.page == "配置" {
						a.profiles(pal)
					} else {
						pageScrollView("home", a.scrolls.forPage("home"), home)
					}
				}
			})
		})
		a.rulePanel(pal, selectedRule)
		a.connectionPanel(pal)
	})
	panes.OnFileDrop(func(files []string) {
		if len(files) > 0 {
			a.update(func() { a.importPath(files[0]) })
		}
	})
	a.mainControls(pal)
	a.profileEditDialog(pal)
	if a.confirm != nil {
		a.confirmDialog(pal, &a.confirm)
	}
}

// Use the current window size even on the first frame of a resize.
func (a *workspace) paneWidth() float32 {
	return min(pageMaxWidth, ui.Current().Size().Get().Width-2*paneInset)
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
	h := max(26, fontPx(20)+6)
	floating(ui.Row().Style(style.Height(h), style.Padding(0, 4, 0, 10), style.MaxWidth(420), style.Radius(h/2), style.TextColor(pal.text), style.Align(style.Center), style.Gap(6)), pal).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot), style.NoShrink(true))
		ui.Text(message).Style(style.FontSize(fontPx(12)), style.TextColor(pal.textMuted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)).Tooltip(message)
		closeBtn := roundButton(pal, "feedback-close", a.tr(label)).Style(style.Width(18), style.Height(18), style.Radius(9))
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
