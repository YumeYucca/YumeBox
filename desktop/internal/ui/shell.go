// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"math"
	"runtime"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const (
	// barMid is the line the title bar's contents center on: the traffic
	// lights, the sidebar's buttons, the panes' headers. topBar is the
	// sidebar's title bar, centered on it, and headerH a header of a card,
	// which starts cardGap down, centered on it too.
	barMid  = 30
	topBar  = 2 * barMid
	headerH = 2 * (barMid - cardGap)
	cardGap = 8 // around the card
	rowH    = 34
)

var sidebarMotion = ui.Animation{Duration: 260 * time.Millisecond, Ease: ui.CubicBezier(0.25, 1, 0.5, 1)}

// chrome is where the sidebar's animation puts things, in whole pixels so
// that edges stay crisp.
type chrome struct {
	shown     float32 // the sidebar's progress, 0 hidden to 1 shown
	sideW     float32 // the sidebar's width as shown
	mainPad   float32 // the left padding of the cards' column
	headerPad float32 // the left padding of the header at the left edge
}

// buttonsLeft places the sidebar's buttons that the header holds while the
// sidebar hides, in the header's coordinates, so that they stay where they
// are in the window, after the traffic lights, as the card slides.
func (ch chrome) buttonsLeft(bar ui.TitleBar) float32 {
	return lead(bar) - (ch.sideW + ch.mainPad)
}

// lead is where the sidebar's buttons start in the window, with the sidebar
// shown or not: after the traffic lights on macOS; elsewhere inside the
// card's edge, which they come over as the sidebar hides.
func lead(bar ui.TitleBar) float32 {
	if ownControls {
		return bar.Left + 2*cardGap
	}
	return bar.Left + cardGap
}

func chromeFor(progress, width float32, bar ui.TitleBar) chrome {
	round := func(v float32) float32 { return float32(math.Round(float64(v))) }
	w := round(width * min(max(progress, 0), 1))
	s := w / width
	pad := round(cardGap * (1 - s))
	hidden, shown := lead(bar)+16+60, width+16
	x := round(hidden + (shown-hidden)*s)
	return chrome{shown: s, sideW: w, mainPad: pad, headerPad: x - w - pad}
}

func (a *workspace) dashboardView() {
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
	a.backdrop(pal, row)
	page := a.page.Get()
	row.Children(func() {
		side := ui.Row().Style(
			style.Width(func() float32 { return a.sidebarChrome(bar).sideW }),
			style.NoShrink(true), style.Align(style.Stretch), style.Overflow(style.ClipX),
		)
		side.Children(func() {
			ui.Column().Style(
				style.Width(func() float32 { return a.sidebarWidth.Get() }),
				style.NoShrink(true), style.Background(pal.sidebar),
				style.MarginLeft(func() float32 { return a.sidebarChrome(bar).sideW - a.sidebarWidth.Get() }),
				style.Opacity(func() float32 { return 0.4 + 0.6*a.sidebarChrome(bar).shown }),
			).Children(func() {
				a.sidebar(cfg, pal, bar)
			})
		})
		main := ui.Column().Style(
			style.Grow(1), style.MinWidth(0),
			style.Padding(func() style.Edges {
				return style.Pad(cardGap, cardGap, cardGap, a.sidebarChrome(bar).mainPad)
			}),
		)
		main.Children(func() {
			ui.Show(func() bool { return a.sidebarChrome(bar).shown > 0.01 }, func() {
				a.resizeSidebarHandle()
			})
			card := paned(ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Radius(14), style.Background(pal.card)), pal).Style(style.Overflow(style.Clip))
			card.Children(func() {
				ui.Row().Style(
					style.Height(headerH), style.NoShrink(true), style.Align(style.Center),
					style.Padding(func() style.Edges {
						return style.Pad(0, 10, 0, a.sidebarChrome(bar).headerPad)
					}),
				).DragWindow().Children(func() {
					ui.Show(func() bool { return a.sidebarChrome(bar).shown < 0.5 }, func() {
						ui.Row().Style(
							style.Position(style.Absolute),
							style.Left(func() float32 { return a.sidebarChrome(bar).buttonsLeft(bar) }),
							style.Top(0), style.Bottom(0), style.Align(style.Center), style.Gap(2),
							style.Opacity(func() float32 { return 1 - 2*a.sidebarChrome(bar).shown }),
						).Children(func() {
							iconButton("show-sidebar", sidebarIcon, a.tr("展开侧栏"), pal, func() { a.collapsed.Set(false) })
							iconButton("new-profile-2", plusIcon, a.tr("添加订阅"), pal, func() { a.edit(profile.New("")) })
						})
					})
					ui.Text(a.tr(pageTitle(page))).Style(style.FontSize(fontPx(14)), style.FontWeight(600), style.TextColor(pal.text), style.SingleLine(true))
					ui.Spacer()
					a.feedback(pal)
					a.controlsRoom(0)
				})
				ui.Column().Style(style.Grow(1), style.MinHeight(0)).Children(func() {
					switch page {
					case "首页":
						a.home(pal, cfg)
					case "配置":
						ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(2, 20, 18, 20), style.Gap(14)).Children(func() { a.profiles(pal) })
					case "代理":
						ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(2, 20, 18, 20), style.Gap(14)).Children(func() { a.proxies(pal) })
					case "连接":
						ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(2, 20, 18, 20), style.Gap(14)).Children(func() { a.connections(pal) })
					case "流量统计":
						ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(2, 20, 18, 20), style.Gap(14)).Children(func() { a.traffic(pal) })
					case "扩展资源":
						ui.Column().Style(style.Grow(1), style.MinHeight(0), style.Padding(2, 20, 18, 20), style.Gap(14)).Children(func() { a.resourcesPage(pal) })
					default:
						a.home(pal, cfg)
					}
				})
			})
		})
	})
	row.OnFileDrop(func(files []string) {
		if len(files) > 0 {
			a.update(func() { a.importPath(files[0]) })
		}
	})
	a.mainControls(pal, cardGap)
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

// sidebarChrome reads the sidebar's current width and animation progress.
func (a *workspace) sidebarChrome(bar ui.TitleBar) chrome {
	return chromeFor(a.sideAnim.Get(), a.sidebarWidth.Get(), bar)
}

// resizeSidebarHandle is the sidebar's edge, which a drag moves; a double
// click puts it back at its default width.
func (a *workspace) resizeSidebarHandle() {
	h := ui.Box().Key("resize-sidebar").Style(style.Position(style.Absolute), style.Left(-4), style.Top(0), style.Bottom(0), style.Width(9), style.Cursor(style.CursorResizeColumn))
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
			a.sideDrag = ev.Window.X - a.sidebarWidth.Peek()
		case ui.PointerMove:
			if a.sideDragging {
				a.setSidebarWidth(ev.Window.X - a.sideDrag)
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
	case "首页", "代理", "配置", "连接", "流量统计", "扩展资源", "设置":
		return page
	}
	return "首页"
}

func (a *workspace) sidebar(cfg model.Settings, pal *palette, bar ui.TitleBar) {
	ui.Column().Style(style.Grow(1), style.Align(style.Stretch)).Children(func() {
		ui.Row().Style(style.Height(topBar), style.NoShrink(true), style.Align(style.Center), style.Padding(0, 12, 0, lead(bar)), style.Gap(2)).DragWindow().Children(func() {
			// After the traffic lights on macOS, at the right; elsewhere the
			// window controls are at the right, and the buttons at the left.
			if runtime.GOOS == "darwin" {
				ui.Spacer()
			}
			iconButton("hide-sidebar", sidebarIcon, a.tr("收起侧栏"), pal, func() { a.collapsed.Set(true) })
			iconButton("new-profile", plusIcon, a.tr("添加订阅"), pal, func() { a.edit(profile.New("")) })
		})
		list := ui.ScrollView().Key("sidebar-nav").Style(style.Grow(1), style.Padding(0, 10, 16, 10)).DragWindow()
		list.Children(func() {
			for _, item := range sections {
				a.sidebarItem(pal, item.label, item.icon)
			}
		})
		a.sidebarFooter(cfg, pal)
	})
}

func (a *workspace) sidebarItem(pal *palette, label, name string) {
	sel := a.page.Get() == label
	row := ui.ButtonBase().Key("nav-"+label).Label(a.tr(label)).Style(
		style.Height(rowH), style.Padding(0, 10), style.Gap(10), style.Align(style.Center), style.Justify(style.Start),
		style.Radius(8), style.Background(style.Transparent), style.Hover(style.Background(pal.rowHover)),
	)
	if sel {
		row.Style(style.Background(pal.rowSelectedInactive))
	} else {
		row.OnClick(func() { a.navigate(label) })
	}
	row.Children(func() {
		fg := pal.text
		ui.Icon(symbols[name]).Style(style.Width(16), style.Height(16), style.TextColor(fg))
		ui.Text(a.tr(label)).Style(style.FontSize(fontPx(13.5)), style.TextColor(fg), style.SingleLine(true))
	})
}

func (a *workspace) sidebarFooter(cfg model.Settings, pal *palette) {
	ui.Row().Style(style.Height(36), style.NoShrink(true), style.Padding(0, 12, 4, 12), style.Gap(2), style.Align(style.Center)).DragWindow().Children(func() {
		iconButton("open-data", folderIcon, a.tr("打开数据目录"), pal, func() { _ = mygo.Shell.OpenPath(a.root) })
		iconButton("settings", gearIcon, a.tr("设置"), pal, func() { a.openSettings("") })
		ui.Spacer()
		dot := pal.textFaint
		switch {
		case a.problem.Get() != "":
			dot = pal.danger
		case a.remote.Get() || a.local.Get().Phase == engine.Running:
			dot = pal.accent
		}
		ui.Row().Style(style.Gap(7), style.Padding(0, 6), style.Align(style.Center)).Children(func() {
			ui.Box().Style(style.Width(6), style.Height(6), style.Radius(3), style.Background(dot))
			label := a.tr(a.status())
			if a.remote.Get() {
				label = a.tr("外部控制器")
			} else {
				label = a.tr(a.status()) + " · " + a.kernelLabel()
			}
			ui.Text(label).Style(style.FontSize(fontPx(12)), style.TextColor(pal.textFaint), style.SingleLine(true)).Tooltip(label)
		})
	})
}

func (a *workspace) feedback(pal *palette) {
	problem, task, notice := a.problem.Get(), a.task.Get(), a.notice.Get()
	if problem == "" && task == "" && notice == "" {
		return
	}
	message := a.tr(notice)
	dot := pal.accent
	if problem != "" {
		message, dot = a.tr(problem), pal.danger
	} else if task != "" {
		message, dot = a.tr(task)+"…", pal.accent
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
	if st.Preview && st.Phase == engine.Running {
		return "节点预览"
	}
	return string(st.Phase)
}
