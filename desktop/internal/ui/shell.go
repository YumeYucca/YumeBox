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

func (a *workspace) mountDashboard(c *ui.Context) {
	cfg := a.cfg.Peek()
	a.applyTheme(c, cfg)
	pal := paletteFor(c)
	bar := c.TitleBar()
	row := ui.Row(c).Fill().AlignItems(ui.Stretch)
	a.backdrop(c, cfg, pal, row)
	sidebarWidth := a.sidebarWidth
	if sidebarWidth < model.MinSidebarWidth {
		sidebarWidth = model.DefaultSidebarWidth
	}
	progress := row.AnimateTo("sidebar", b2f(!a.collapsed.Get()), sidebarMotion)
	ch := chromeFor(progress, sidebarWidth, bar)
	page := a.page.Get()
	row.Children(func() {
		side := ui.Row(c).Width(ch.sideW).Shrink(0).AlignItems(ui.Stretch).ClipX()
		side.Children(func() {
			ui.Column(c).Width(sidebarWidth).Shrink(0).Background(pal.card).Margin(0, 0, 0, ch.sideW-sidebarWidth).
				Opacity(0.4 + 0.6*ch.shown).Children(func() {
				a.sidebar(c, cfg, pal, bar)
			})
		})
		main := ui.Column(c).Grow(1).MinWidth(0).Padding(cardGap, cardGap, cardGap, ch.mainPad).DragWindow()
		main.Children(func() {
			if ch.shown > 0.01 {
				a.resizeSidebarHandle(c)
			}
			leftRound := 14 * (1 - ch.shown)
			card := panedNoLeft(ui.Column(c).Grow(1).MinHeight(0).Radius(leftRound, 14, 14, leftRound).Background(pal.card), pal).Clip()
			card.Children(func() {
				ui.Row(c).Height(headerH).Shrink(0).AlignItems(ui.Center).Padding(0, 10, 0, ch.headerPad).DragWindow().Children(func() {
					if ch.shown < 0.5 {
						ui.Row(c).Absolute().Left(ch.buttonsLeft(bar)).Top(0).Bottom(0).AlignItems(ui.Center).Gap(2).
							Opacity(1 - 2*ch.shown).Children(func() {
							iconButton(c, "show-sidebar", sidebarIcon, a.tr("展开侧栏"), pal, func() { a.collapsed.Set(false) })
							iconButton(c, "new-profile-2", plusIcon, a.tr("添加订阅"), pal, func() { a.edit(profile.New("")) })
						})
					}
					ui.Text(c, a.tr(pageTitle(page))).FontSize(14).FontWeight(600).TextColor(pal.text).SingleLine()
					ui.Spacer(c)
					a.feedback(c, pal)
					a.controlsRoom(c, 0)
				})
				ui.Column(c).Grow(1).MinHeight(0).Children(func() {
					switch page {
					case "首页":
						a.home(c, pal, cfg)
					case "配置":
						ui.Column(c).Grow(1).MinHeight(0).Padding(2, 20, 18, 20).Gap(14).Children(func() { a.profiles(c, pal) })
					case "代理":
						ui.Column(c).Grow(1).MinHeight(0).Padding(2, 20, 18, 20).Gap(14).Children(func() { a.proxies(c, pal) })
					case "连接":
						ui.Column(c).Grow(1).MinHeight(0).Padding(2, 20, 18, 20).Gap(14).Children(func() { a.connections(c, pal) })
					case "流量统计":
						ui.Column(c).Grow(1).MinHeight(0).Padding(2, 20, 18, 20).Gap(14).Children(func() { a.traffic(c, pal) })
					case "扩展资源":
						ui.Column(c).Grow(1).MinHeight(0).Padding(2, 20, 18, 20).Gap(14).Children(func() { a.resourcesPage(c, pal) })
					default:
						a.home(c, pal, cfg)
					}
				})
			})
		})
	})
	a.mainControls(c, pal, cardGap)
	if files := row.DroppedFiles(); len(files) > 0 {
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
		confirmDialog(c, pal, &a.confirm)
	}
}

// resizeSidebarHandle is the sidebar's edge, which a drag moves; a double
// click puts it back at its default width.
func (a *workspace) resizeSidebarHandle(c *ui.Context) {
	h := ui.Box(c.Key("resize-sidebar")).Absolute().Left(-4).Top(0).Bottom(0).Width(9).Cursor(ui.CursorResizeColumn)
	if dx, _, ok := h.Dragged(); ok {
		if a.sideDrag == 0 {
			a.sideDrag = a.sidebarWidth
		}
		a.sideDrag += dx
		a.sidebarWidth = min(max(a.sideDrag, model.MinSidebarWidth), model.MaxSidebarWidth)
	} else if a.sideDrag != 0 && !h.Pressed() {
		a.sideDrag = 0
		a.persistSidebarWidth()
	}
	if h.DoubleClicked() {
		a.sidebarWidth = model.DefaultSidebarWidth
		a.persistSidebarWidth()
	}
}

func pageTitle(page string) string {
	switch page {
	case "首页", "代理", "配置", "连接", "流量统计", "扩展资源", "设置":
		return page
	}
	return "首页"
}

func (a *workspace) sidebar(c *ui.Context, cfg model.Settings, pal *palette, bar ui.TitleBar) {
	ui.Column(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
		ui.Row(c).Height(topBar).Shrink(0).AlignItems(ui.Center).Padding(0, 12, 0, lead(bar)).Gap(2).DragWindow().Children(func() {
			// After the traffic lights on macOS, at the right; elsewhere the
			// window controls are at the right, and the buttons at the left.
			if runtime.GOOS == "darwin" {
				ui.Spacer(c)
			}
			iconButton(c, "hide-sidebar", sidebarIcon, a.tr("收起侧栏"), pal, func() { a.collapsed.Set(true) })
			iconButton(c, "new-profile", plusIcon, a.tr("添加订阅"), pal, func() { a.edit(profile.New("")) })
		})
		list := ui.Scroll(c.Key("sidebar-nav")).Grow(1).Padding(0, 10, 16, 10).DragWindow()
		list.Children(func() {
			for _, item := range sections {
				a.sidebarItem(c, pal, item.label, item.icon)
			}
		})
		a.sidebarFooter(c, cfg, pal)
	})
}

func (a *workspace) sidebarItem(c *ui.Context, pal *palette, label, name string) {
	sel := a.page.Get() == label
	row := ui.Row(c.Key("nav-"+label)).Height(rowH).Padding(0, 10).Gap(10).AlignItems(ui.Center).Radius(8)
	if pal.dark {
		row.Border(1, ui.Transparent) // room for the chosen row's edge
	}
	bg := ui.Transparent
	switch {
	case sel:
		bg = pal.rowSelected
		chosen(row, pal)
	case row.Hovered():
		bg = pal.rowHover
	}
	row.Background(row.AnimateColor("bg", bg, ui.Animation{Duration: 110 * time.Millisecond}))
	if (row.Pressed() || row.Clicked()) && !sel {
		a.navigate(label)
	}
	row.Children(func() {
		ic := ui.Icon(c, symbols[name]).Size(16, 16).TextColor(pal.textMuted)
		if sel {
			ic.TextColor(pal.accent)
		}
		ui.Text(c, a.tr(label)).FontSize(13.5).TextColor(pal.text).SingleLine()
	})
}

func (a *workspace) sidebarFooter(c *ui.Context, cfg model.Settings, pal *palette) {
	ui.Row(c).Height(36).Shrink(0).Padding(0, 12, 4, 12).Gap(2).AlignItems(ui.Center).DragWindow().Children(func() {
		iconButton(c, "open-data", folderIcon, a.tr("打开数据目录"), pal, func() { _ = mygo.Shell.OpenPath(a.root) })
		iconButton(c, "settings", gearIcon, a.tr("设置"), pal, func() { a.openSettings("") })
		ui.Spacer(c)
		dot := pal.textFaint
		switch {
		case a.problem.Get() != "":
			dot = pal.danger
		case a.remote.Get() || a.local.Get().Phase == engine.Running:
			dot = pal.accent
		}
		ui.Row(c).Gap(7).Padding(0, 6).AlignItems(ui.Center).Children(func() {
			ui.Box(c).Size(6, 6).Radius(3).Background(dot)
			label := a.tr(a.status())
			if a.remote.Get() {
				label = a.tr("外部控制器")
			} else {
				label = a.tr(a.status()) + " · " + a.kernelLabel()
			}
			ui.Text(c, label).FontSize(12).TextColor(pal.textFaint).SingleLine().Tooltip(label)
		})
	})
}

func (a *workspace) feedback(c *ui.Context, pal *palette) {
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
	raised(ui.Row(c).Height(26).Padding(0, 4, 0, 10).MaxWidth(420).Radius(13).Background(pal.chip).TextColor(pal.text).AlignItems(ui.Center).Gap(6), pal).Children(func() {
		ui.Box(c).Size(6, 6).Radius(3).Background(dot).Shrink(0)
		ui.Text(c, message).FontSize(12).TextColor(pal.textMuted).SingleLine().Ellipsis("…").MinWidth(0).Tooltip(message)
		closeBtn := ui.ButtonBase(c.Key("feedback-close")).Size(18, 18).Radius(9).Center().Label(a.tr(funcLabel(a.busy.Get()))).TextColor(pal.textMuted)
		if closeBtn.Hovered() {
			closeBtn.Background(pal.rowHover)
		}
		closeBtn.Children(func() { ui.Icon(c, closeIcon).Size(11, 11) })
		if closeBtn.Clicked() {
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
