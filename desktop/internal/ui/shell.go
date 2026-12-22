// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"math"
	"strconv"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// Both windows share the native title bar centre line.
	barMid      = 30
	topBar      = 2 * barMid
	headerH     = topBar - 2*paneInset
	minMainW    = 440 + paneGap + 2*paneBorder
	headerRight = 14
	pageInset   = 18
	rowH        = 34
	sideToggleW = 28
)

var sidebarMotion = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(0.25, 1, 0.5, 1)}

// Round sidebar animation positions so the text stays sharp.
type chrome struct {
	shown     float32 // the sidebar's progress, 0 hidden to 1 shown
	sideW     float32 // the sidebar's width as shown
	paneGapL  float32 // opens as the sidebar slides away
	headerPad float32 // the left padding of the header at the left edge
}

// The sidebar toggle stays after the platform traffic lights throughout the slide.
func lead(bar ui.TitleBar) float32 {
	if ownControls {
		return bar.Left + 16
	}
	return bar.Left + 8
}

func chromeFor(progress, width float32, bar ui.TitleBar) chrome {
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	w := round(width * min(max(progress, 0), 1))
	s := w / width
	gap := round(paneGap * (1 - s))
	hidden, shown := lead(bar)+sideToggleW+16, width+paneBorder+pageInset
	x := round(hidden + (shown-hidden)*s)
	return chrome{shown: s, sideW: w, paneGapL: gap, headerPad: x - w - gap - paneBorder}
}

func (a *workspace) dashboardView() {
	ui.Shortcut(ui.Cmd, ui.KeyComma, func() { a.openSettings("") })
	a.watchServiceChecks()
	a.sideAnim = ui.AnimateTo(func() float32 {
		if a.collapsed.Get() {
			return 0
		}
		return 1
	}, sidebarMotion)
	ui.Effect(func() {
		cfg := a.cfg.Get()
		_ = ui.Untrack(func() bool { a.applyTheme(cfg); return true })
	})
	ui.Dynamic(func() {
		_ = a.rev.Get()
		a.mountDashboard()
	})
}

func (a *workspace) mountDashboard() {
	c := ui.Current()
	cfg := a.cfg.Peek()
	pal := paletteFor()
	bar := c.TitleBar().Get()
	row := ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch))
	windowBackground(pal)
	page := a.page.Get()
	monitorPage := page == "代理" || page == "首页" || page == "规则" || page == "连接" || page == "运行日志"
	row.Children(func() {
		side := ui.Row().Style(
			style.Width(func() float32 { return a.sidebarChrome(bar).sideW }),
			style.NoShrink(true), style.Align(style.Stretch), style.Overflow(style.ClipX),
		)
		side.Children(func() {
			vibrant := c.Vibrancy()
			sidebarMaterial(ui.Column().Style(
				style.Width(func() float32 { return a.visibleSidebarWidth() }),
				style.NoShrink(true),
				style.MarginLeft(func() float32 { return a.sidebarChrome(bar).sideW - a.visibleSidebarWidth() }),
				style.Opacity(func() float32 { return 0.4 + 0.6*a.sidebarChrome(bar).shown }),
			), vibrant, cfg.Material, pal).Children(func() {
				a.sidebar(pal)
			})
		})
		windowPane(pal).Style(style.MarginLeft(func() float32 { return a.sidebarChrome(bar).paneGapL })).Children(func() {
			contentWidth := func() float32 { return a.paneWidth() - 2*pageInset }
			ui.Row().Style(
				style.Height(headerH), style.NoShrink(true), style.Align(style.Center), style.ZIndex(1),
				style.Padding(func() style.Edges {
					return style.Pad(0, headerRight+controlsRoom(), 0, a.sidebarChrome(bar).headerPad)
				}),
			).DragWindow().Children(func() {
				title := a.tr(pageTitle(page))
				titleStyle := style.Of(style.FontSize(fontPx(20)), style.FontWeight(650), style.SingleLine(true))
				heading := ui.Text(title).Style(titleStyle, style.TextColor(pal.text), style.Ellipsis("…"), style.MinWidth(0))
				if monitorPage {
					titleWidth := float32(math.Ceil(float64(c.ShapeText(title, titleStyle, 0).Width))) + 2
					// Account for the title and window controls while the sidebar slides.
					space := func() float32 {
						return a.paneWidth() - a.sidebarChrome(bar).headerPad - headerRight - controlsRoom() - toolbarGap
					}
					heading.Tooltip(title)
					a.monitorToolbar(pal, page, func() float32 { return space() - titleWidth })
				} else {
					ui.Spacer()
					a.feedback(pal)
				}
			})
			if monitorPage {
				ui.Dynamic(func() {
					if a.problem.Get() == "" && a.task.Get() == "" && a.notice.Get() == "" {
						return
					}
					// Keep the chart and node targets fixed while a request is in flight.
					if page == "代理" || page == "首页" {
						ui.Row().Style(style.Position(style.Absolute), style.Bottom(18), style.Left(18), style.Right(18), style.Justify(style.Center), style.ZIndex(2)).Children(func() { a.feedback(pal) })
						return
					}
					ui.Row().Style(style.Padding(2, 18), style.Justify(style.End), style.NoShrink(true), style.ZIndex(1)).Children(func() { a.feedback(pal) })
				})
			}
			ui.Column().Style(style.Grow(1), style.MinHeight(0), style.MinWidth(0), style.Gap(12)).Children(func() {
				switch page {
				case "配置":
					a.profiles(pal)
				case "代理":
					a.proxies(pal, contentWidth)
				case "外部资源":
					a.resourcesPage(pal)
				case "规则":
					a.rulesPage(pal)
				case "连接":
					a.connections(pal)
				case "运行日志":
					a.logsPage(pal)
				default:
					a.overview(pal)
				}
			})
		})
		ui.Row().Style(style.Position(style.Absolute), style.Left(lead(bar)), style.Top(barMid-13), style.ZIndex(2)).DragWindow().Children(func() {
			ui.Dynamic(func() {
				label := "收起侧栏"
				if a.collapsed.Get() {
					label = "展开侧栏"
				}
				iconButton("toggle-sidebar", sidebarIcon, a.tr(label), pal, func() { a.collapsed.Set(!a.collapsed.Peek()) })
			})
		})
		ui.Show(func() bool { return !a.collapsed.Get() && a.sideAnim.Get() >= 1 }, func() {
			a.resizeSidebarHandle(bar, pal)
		})
	})
	row.OnFileDrop(func(files []string) {
		if len(files) > 0 {
			a.update(func() { a.importPath(files[0]) })
		}
	})
	a.mainControls(pal)
	if notice := a.notice.Get(); notice != "" {
		if notice != a.shownNotice {
			a.shownNotice, a.notifyAt = notice, time.Now()
		}
		left := 4*time.Second - time.Since(a.notifyAt)
		if left <= 0 {
			a.update(func() { a.notice.Set("") })
		} else {
			c.After(left, func() { a.update(func() { a.notice.Set("") }) })
		}
	} else {
		a.shownNotice = ""
	}
	if a.confirm != nil {
		confirmDialog(pal, &a.confirm)
	}
}

// Element.Size reports the last frame. Use the current window and sidebar
// for responsive layouts so controls still fit during a live resize.
func (a *workspace) paneWidth() float32 {
	c := ui.Current()
	ch := a.sidebarChrome(c.TitleBar().Get())
	return c.Size().Get().Width - ch.sideW - ch.paneGapL - paneGap - 2*paneBorder
}

// A wide saved sidebar must still leave room for the smallest dashboard.
func (a *workspace) visibleSidebarWidth() float32 {
	return min(a.sidebarWidth.Get(), max(model.MinSidebarWidth, ui.Current().Size().Get().Width-minMainW))
}

func (a *workspace) sidebarChrome(bar ui.TitleBar) chrome {
	return chromeFor(a.sideAnim.Get(), a.visibleSidebarWidth(), bar)
}

// resizeSidebarHandle is the sidebar's edge, which a drag moves; a double
// click puts it back at its default width.
func (a *workspace) resizeSidebarHandle(bar ui.TitleBar, pal *palette) {
	h := ui.Box().Key("resize-sidebar").KeepFocus().Style(
		style.Position(style.Absolute), style.Left(func() float32 { return a.sidebarChrome(bar).sideW - 4 }),
		style.Top(paneGap+workspaceCardRadius), style.Bottom(paneGap+workspaceCardRadius),
		style.Width(9), style.ZIndex(3), style.Cursor(style.CursorResizeColumn),
	)
	h.Draw(func(p *ui.Painter, r ui.Rect) {
		if p.Hovered() || a.sideDragging {
			p.Fill(ui.Rect{X: r.X + 4, Y: r.Y, W: 1, H: r.H}, pal.textMuted, 0)
		}
	})
	h.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Clicks >= 2 {
				a.sideDragging = false
				a.setSidebarWidth(model.DefaultSidebarWidth)
				a.persistSidebarWidth()
				return
			}
			a.sideDragging = true
			a.sideDrag = ev.Window.X - a.visibleSidebarWidth()
		case ui.PointerMove:
			if a.sideDragging {
				a.setSidebarWidth(min(ev.Window.X-a.sideDrag, ui.Current().Size().Peek().Width-minMainW))
			}
		case ui.PointerRelease, ui.PointerCancel:
			if a.sideDragging {
				a.sideDragging = false
				a.persistSidebarWidth()
			}
		}
	})
}

func pageTitle(page string) string {
	switch page {
	case "首页", "代理", "配置", "外部资源", "规则", "连接", "运行日志", "设置":
		return page
	}
	return "首页"
}

func (a *workspace) sidebar(pal *palette) {
	ui.Column().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Height(topBar), style.NoShrink(true)).DragWindow()
		list := ui.ScrollView().Key("sidebar-nav").Style(style.Grow(1), style.MinHeight(0), style.Padding(0, 10, 16, 10)).DragWindow()
		list.Children(func() {
			for i, group := range sidebarGroups {
				if i > 0 {
					workspaceRule(pal).Style(style.Margin(9, 10))
				}
				for _, item := range group {
					a.sidebarItem(pal, item)
				}
			}
		})
		a.sidebarFooter(pal)
	})
}

func (a *workspace) sidebarItem(pal *palette, item sidebarNavItem) {
	label := item.label
	sel := a.page.Get() == label
	row := ui.ButtonBase().Key("nav-" + label).Label(a.tr(label)).Style(navRow(pal))
	if sel {
		row.Style(pal.selectionFill())
	} else {
		row.OnClick(func() { a.navigate(label) })
	}
	row.Children(func() {
		navigationIcon(symbols[item.icon], item.color)
		ui.Text(a.tr(label)).Style(style.FontSize(fontPx(13.5)), style.Grow(1), style.MinWidth(0), style.Ellipsis("…"), style.TextColor(pal.text), style.SingleLine(true)).TooltipTruncated()
		muted := pal.textFaint
		if sel {
			muted = pal.text
		}
		switch label {
		case "配置", "连接", "运行日志":
			ui.Text(func() string {
				switch label {
				case "配置":
					return strconv.Itoa(len(a.library.Get().Profiles))
				case "连接":
					return strconv.Itoa(len(a.metrics.Get().Connections))
				default:
					return strconv.Itoa(len(a.coreLogs.Get()) + len(a.events.Get()))
				}
			}).Style(style.FontSize(fontPx(11.5)), style.TextColor(muted), style.FontFeatures("tnum"), style.NoShrink(true))
		}
	})
}

func (a *workspace) sidebarFooter(pal *palette) {
	label := a.tr("设置")
	ui.ButtonBase().Key("settings").Label(label).Style(navRow(pal), style.Margin(4, 10, 12, 10)).Children(func() {
		navigationIcon(gearIcon, hx(0x737782))
		ui.Text(label).Style(style.FontSize(fontPx(13.5)), style.SingleLine(true), style.MinWidth(0), style.Ellipsis("…"))
	}).OnClick(func() { a.openSettings("") })
}

func (a *workspace) feedback(pal *palette) {
	problem, task, notice := a.problem.Get(), a.task.Get(), a.notice.Get()
	if problem == "" && task == "" && notice == "" {
		return
	}
	message := a.tr(notice)
	dot := pal.textMuted
	if problem != "" {
		message, dot = a.tr(problem), pal.danger
	} else if task != "" {
		message, dot = a.tr(task)+"…", pal.textMuted
	}
	raised(ui.Row().Style(style.Height(26), style.Padding(0, 4, 0, 10), style.MaxWidth(420), style.Radius(13), style.Background(pal.chip), style.TextColor(pal.text), style.Align(style.Center), style.Gap(6)), pal).Children(func() {
		ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot), style.NoShrink(true))
		ui.Text(message).Style(style.FontSize(fontPx(12)), style.TextColor(pal.textMuted), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0)).Tooltip(message)
		closeBtn := ui.ButtonBase().Key("feedback-close").Style(style.Width(18), style.Height(18), style.Radius(9), style.Align(style.Center), style.Justify(style.Center), style.TextColor(pal.textMuted), style.Hover(style.Background(pal.rowHover))).Label(a.tr(funcLabel(a.busy.Get())))
		closeBtn.Children(func() { ui.Icon(closeIcon).Style(style.Width(11), style.Height(11)) })
		closeBtn.OnClick(func() {
			if a.busy.Peek() {
				if a.cancel != nil {
					a.cancel()
				}
				return
			}
			a.problem.Set("")
			a.notice.Set("")
		})
	})
}

func b2f(b bool) float32 {
	if b {
		return 1
	}
	return 0
}

func funcLabel(busy bool) string {
	if busy {
		return "取消"
	}
	return "关闭"
}

func (a *workspace) status() string {
	if a.remote.Get() {
		return "外部控制器"
	}
	st := a.local.Get()
	return string(st.Phase)
}
