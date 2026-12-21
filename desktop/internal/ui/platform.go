// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"os"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// ownControls is true on platforms where the app draws the window buttons.
// macOS keeps its native traffic lights.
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

// windowControls are a window's minimize, maximize and close buttons.
func (a *workspace) windowControls(pal *palette, w *mygo.Window) {
	if !showControls || w == nil {
		return
	}
	ui.Row(appCtx).Key("window-controls").Gap(2).AlignItems(ui.Center).Shrink(0).Margin(0, 0, 0, 6).Children(func() {
		a.controlButtons(pal, w)
	})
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
	appCtx.Key("maximize")
	m := ui.ButtonBase(appCtx).Label(label).MaximizeButton().
		Width(28).Height(26).Radius(6).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).TextColor(pal.textMuted)
	if m.Hovered() {
		m = m.Background(pal.rowHover).TextColor(pal.text)
	}
	if m.Pressed() {
		m = m.Background(pal.rowHover.Alpha(0.12))
	}
	m.Children(func() { ui.Icon(appCtx, svg).FontSize(16) })
	if m.Clicked() {
		if maximized {
			w.Unmaximize()
		} else {
			w.Maximize()
		}
	}
	appCtx.Key("close-window")
	b := ui.ButtonBase(appCtx).Label(a.tr("关闭")).Tooltip(a.tr("关闭")).
		Width(28).Height(26).Radius(6).AlignItems(ui.Center).Justify(ui.Center).Cursor(ui.CursorPointer).TextColor(pal.textMuted)
	if b.Hovered() {
		b = b.Background(pal.danger).TextColor(ui.RGB(255, 255, 255))
	}
	if b.Pressed() {
		b = b.Background(pal.danger).TextColor(ui.RGB(255, 255, 255))
	}
	b.Children(func() { ui.Icon(appCtx, closeIcon).FontSize(16) })
	if b.Clicked() {
		w.Close()
	}
}
