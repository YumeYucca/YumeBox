// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"os"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Windows and Linux draw the window controls in the shared title bar.
// macOS keeps the native traffic lights.
var ownControls = runtime.GOOS != "darwin"

// showControls tells that the window controls show (ownControls): where
// the desktop's title bars have buttons (mygo.Theme.WindowButtons), not
// under a tiling compositor, as Hyprland or Sway, which gives windows none,
// or where the user emptied the button layout, as users of tiling window
// managers on X11 do; nor under KWin on Wayland, whose own title bar has
// them. YUMEBOX_WINDOW_CONTROLS=1 or 0 shows or hides them all the same.
// followWindowButtons keeps it in step. Main thread only.
var showControls = ownControls

// followWindowButtons sets showControls, and again as the desktop's button
// layout changes. Once the app is ready.
func followWindowButtons() {
	if !ownControls {
		return
	}
	update := func() { showControls = controlsWanted(os.Getenv, mygo.Theme.WindowButtons()) }
	update()
	mygo.Theme.OnUpdated(update)
}

// controlsWanted tells that the app should draw the window controls, where
// the desktop's title bars have buttons, unless YUMEBOX_WINDOW_CONTROLS
// says otherwise.
func controlsWanted(getenv func(string) string, buttons mygo.WindowButtons) bool {
	switch strings.ToLower(strings.TrimSpace(getenv("YUMEBOX_WINDOW_CONTROLS"))) {
	case "1", "true", "yes", "on", "show":
		return true
	case "0", "false", "no", "off", "hide":
		return false
	}
	return !buttons.Empty()
}

// framed sets a window's frame: the title bar hidden, under the traffic
// lights on macOS and without its buttons elsewhere (ownControls), which
// keeps the edges that resize the window.
func framed(o mygo.WindowOptions) mygo.WindowOptions {
	// Windows chooses its redirection surface when the window is created;
	// a material must be present here even when accessibility later disables it.
	o.Vibrancy = mygo.VibrancySidebar
	if ownControls {
		o.TitleBarStyle = mygo.TitleBarHidden
		o.HideWindowButtons = true
		// No menu bar over the sidebar and the cards: Alt and F10 show the
		// menus, whose shortcuts work all the same.
		o.AutoHideMenuBar = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = topBar
	// The lights' buttons are 16 tall, and MyGo puts them a DIP above the
	// position: centered on barMid, as the sidebar's buttons and the
	// panes' headers are.
	o.TrafficLightPosition = &mygo.Point{X: 18, Y: barMid - 7}
	return o
}

// controlsW is the window controls' width: three buttons, two apart.
const controlsW = 3*28 + 2*2

// windowControls are a window's minimize, maximize and close buttons, as
// drawn at the right of the Settings window's header.
func (a *workspace) windowControls(pal *palette, w *mygo.Window) {
	if !showControls || w == nil {
		return
	}
	ui.Row().Key("window-controls").Style(s.Gap(2), s.Align(s.Center), s.NoShrink(true), s.Margin(0, 0, 0, 6)).Children(func() {
		a.controlButtons(pal, w)
	})
}

// Stay at the window edge during the sidebar animation.
func (a *workspace) mainControls(pal *palette) {
	if !showControls || a.win.Load() == nil {
		return
	}
	ui.Row().Key("main-controls").Style(s.Position(s.Absolute), s.Right(paneInset+headerRight), s.Top(barMid-13), s.Gap(2), s.Align(s.Center)).DragWindow().Children(func() {
		a.controlButtons(pal, a.win.Load())
	})
}

// Reserve the same space on the first frame, before NewWindow returns.
func controlsRoom() float32 {
	if showControls {
		return controlsW + 16
	}
	return 10
}

// controlButtons are the window controls' buttons.
func (a *workspace) controlButtons(pal *palette, w *mygo.Window) {
	iconButton("minimize", minimizeIcon, a.tr("最小化"), pal, w.Minimize)
	// The system's maximize button for the pointer, which brings Windows
	// 11's snap layouts as it rests there: no tooltip over them.
	maximized := w.IsMaximized()
	label, svg := a.tr("最大化"), maximizeIcon
	if maximized {
		label, svg = a.tr("还原"), restoreIcon
	}
	m := ui.ButtonBase().Key("maximize").Label(label).MaximizeButton().Style(
		s.Width(28), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
		s.Pressed(s.Background(pal.rowHover.Alpha(0.12))),
	)
	m.Children(func() { ui.Icon(svg).Style(s.Width(16), s.Height(16)) })
	m.OnClick(func() {
		if maximized {
			w.Unmaximize()
		} else {
			w.Maximize()
		}
	})
	b := ui.ButtonBase().Key("close-window").Label(a.tr("关闭")).Tooltip(a.tr("关闭")).Style(
		s.Width(28), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center), s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.danger), s.TextColor(s.RGB(255, 255, 255))),
		s.Pressed(s.Background(pal.danger), s.TextColor(s.RGB(255, 255, 255))),
	)
	b.Children(func() { ui.Icon(closeIcon).Style(s.Width(16), s.Height(16)) })
	b.OnClick(func() {
		w.Close()
	})
}
