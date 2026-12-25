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
func followWindowButtons(onChange func()) {
	if !ownControls {
		return
	}
	update := func() {
		next := controlsWanted(os.Getenv, mygo.Theme.WindowButtons())
		if next != showControls {
			showControls = next
			if onChange != nil {
				onChange()
			}
		}
	}
	showControls = controlsWanted(os.Getenv, mygo.Theme.WindowButtons())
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
		// Alt and F10 still show the menus while the menu bar is hidden.
		o.AutoHideMenuBar = true
		return o
	}
	o.TitleBarStyle = mygo.TitleBarHiddenInset
	o.TitleBarHeight = topBar
	// The lights' buttons are 16 tall, and MyGo puts them a DIP above the
	// position, centered on barMid with the navigation and tools.
	o.TrafficLightPosition = &mygo.Point{X: 18, Y: barMid - 7}
	return o
}

const (
	windowButtonWidth  = 28
	windowButtonHeight = 26
	windowButtonGap    = 2
	controlsW          = 3*windowButtonWidth + 2*windowButtonGap
)

// windowControls are a window's minimize, maximize and close buttons, as
// drawn at the right of the Settings window's header.
func (a *workspace) windowControls(pal *palette, w *mygo.Window) {
	if !showControls || w == nil {
		return
	}
	ui.Row().Key("window-controls").Style(s.Gap(windowButtonGap), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		a.controlButtons(pal, w)
	})
}

// Keep window controls outside the page toolbar's transition.
func (a *workspace) mainControls(pal *palette) {
	w := mygo.CurrentWindow()
	if !showControls || w == nil {
		return
	}
	ui.Row().Key("main-controls").Style(
		s.Position(s.Absolute), s.Right(paneInset+headerRight), s.Top(barMid-windowButtonHeight/2),
		s.Gap(windowButtonGap), s.Align(s.Center),
	).DragWindow().Children(func() {
		a.controlButtons(pal, w)
	})
}

// Reserve the same space on the first frame, before NewWindow returns.
func controlsRoom() float32 {
	if showControls {
		return controlsW + 16
	}
	return 10
}

func (a *workspace) controlButtons(pal *palette, w *mygo.Window) {
	button := func(key string, icon *ui.SVG, label string, click func()) ui.Element {
		return ui.ButtonBase().Key(key).Label(label).Style(
			s.Width(windowButtonWidth), s.Height(windowButtonHeight), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(pal.textMuted), s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
			s.Pressed(s.Background(pal.rowPressed)),
		).Children(func() {
			ui.Icon(icon).Style(s.Width(16), s.Height(16))
		}).OnClick(click)
	}
	button("minimize", minimizeIcon, a.tr("最小化"), w.Minimize).Tooltip(a.tr("最小化"))

	// The title bar double-click and system shortcuts also change this state.
	maximized := ui.NewSignal(w.IsMaximized())
	ui.OnCleanup(w.OnMaximize(func() { w.Update(func() { maximized.Set(true) }) }))
	ui.OnCleanup(w.OnUnmaximize(func() { w.Update(func() { maximized.Set(false) }) }))
	ui.DynamicOn(maximized.Get, func(full bool) {
		label, icon := a.tr("最大化"), maximizeIcon
		if full {
			label, icon = a.tr("还原"), restoreIcon
		}
		// Leave the hover target to Windows 11's snap layouts.
		button("maximize", icon, label, w.ToggleMaximize).MaximizeButton()
	})
	button("close-window", closeIcon, a.tr("关闭"), w.Close).Tooltip(a.tr("关闭")).Style(
		s.Hover(s.Background(pal.danger), s.TextColor(pal.onAccent)),
		s.Pressed(s.Background(pal.danger.Mix(pal.onAccent, .1)), s.TextColor(pal.onAccent)),
	)
}
