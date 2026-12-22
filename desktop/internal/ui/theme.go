// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"runtime"
	"sync/atomic"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	iconPNG, _ = resources.Files.ReadFile("icon.png")
	icon       = mustDecodeBitmap(iconPNG)
)

func loadBitmap(name string) *ui.Bitmap {
	data, err := resources.Files.ReadFile(name)
	if err != nil {
		panic(err)
	}
	return mustDecodeBitmap(data)
}

func mustDecodeBitmap(data []byte) *ui.Bitmap {
	bitmap, err := ui.DecodeBitmap(data)
	if err != nil {
		panic(err)
	}
	return bitmap
}

// palette is the app's colors, for the light and the dark appearance, as
// Kero draws them.
type palette struct {
	dark    bool
	base    s.Color
	sidebar s.Color

	text                s.Color
	textMuted           s.Color // project headers, times
	textFaint           s.Color // counts, hints
	rowHover            s.Color
	rowSelected         s.Color
	rowSelectedInactive s.Color // current page in the settings nav, Winc's selected_inactive
	rowSelBorder        s.Color
	rowShadow           s.Color

	card        s.Color // cards
	cardBorder  s.Color
	cardShadow  s.Color
	cardShadow2 s.Color
	floatShadow s.Color
	cardDim     s.Color // a pane the user is not in
	// edge and edgeHigh are the hairlines around surfaces in the dark:
	// cards and rows, and what floats or takes a click.
	edge     s.Color
	edgeHigh s.Color
	// veil fades a pane the user is not in, its text too.
	veil     s.Color
	buttonBg s.Color
	// Controls' faces: buttons, fields, selects, a segmented control's
	// choice. Light ones stand on a soft shadow; dark ones on their
	// lighter fill alone, with a hint of light along their top.
	control       s.Color
	controlHover  s.Color
	controlShadow bool
	controlLight  s.Color
	divider       s.Color
	chip          s.Color
	search        s.Color // sidebar search field fill

	attention  s.Color // needs you
	attnSoft   s.Color
	done       s.Color // the filled check
	onDone     s.Color
	danger     s.Color
	success    s.Color
	accent     s.Color
	accentFill s.Color // filled blocks and primary buttons
	onAccent   s.Color // text and symbols on accentFill

	overlay   s.Color // behind dialogs
	popover   s.Color
	kbd       s.Color
	kbdBorder s.Color
}

var (
	fontChoice       atomic.Value
	fontWeightChoice atomic.Int64
	fontSizeChoice   atomic.Int64
)

// rememberTheme keeps the font choices the settings name.
func rememberTheme(cfg model.Settings) {
	fontChoice.Store(cfg.Font)
	w := cfg.FontWeight
	if w < 100 || w > 900 {
		w = 400
	}
	fontWeightChoice.Store(int64(w))
	size := cfg.FontSize
	if size < model.MinFontSize || size > model.MaxFontSize {
		size = model.DefaultFontSize
	}
	fontSizeChoice.Store(int64(size))
}

// fontPx scales a design text size by the interface font size setting;
// the layout's sizes are authored at model.DefaultFontSize.
func fontPx(base float32) float32 {
	size := float32(fontSizeChoice.Load())
	if size <= 0 {
		size = model.DefaultFontSize
	}
	return base * size / model.DefaultFontSize
}

// fontScale is the interface font size relative to the default.
func fontScale() float32 {
	size := float32(fontSizeChoice.Load())
	if size <= 0 {
		return 1
	}
	return size / model.DefaultFontSize
}

// paletteFor is the colors of the window c draws: Cursor Light or Cursor
// Night for the appearance shown.
func paletteFor() *palette {
	c := ui.Current()
	return cursorPalette(c.Theme().Dark)
}

// borderless builds the complete mygo 1.0 theme for a Cursor appearance:
// every palette token is filled so built-in controls, menus, tooltips and
// scroll bars follow the same colors as the app's own elements.
func borderless(pal *palette) *ui.Theme {
	base := ui.LightTheme()
	if pal.dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.Background = pal.base
	t.Surface = pal.control
	t.SurfaceHover = pal.controlHover
	t.SurfacePressed = pal.controlHover.Mix(pal.text, 0.06)
	t.Border = pal.cardBorder
	t.BorderStrong = pal.cardBorder.Mix(pal.text, 0.18)
	t.Text = pal.text
	t.TextMuted = pal.textMuted
	t.Accent = pal.accentFill
	t.AccentHover = pal.accentFill
	t.AccentPressed = pal.accentFill.Mix(s.Hex("#000000"), 0.14)
	t.AccentText = pal.onAccent
	t.InactiveAccent = pal.textFaint
	t.Danger = pal.danger
	t.Warning = pal.attention
	t.Success = pal.success
	t.Selection = pal.text.Alpha(0.18)
	t.Focus = pal.accent
	t.Scrollbar = pal.textFaint
	t.Inverse = pal.text
	t.InverseText = pal.card
	t.Radius = 7
	if family, _ := fontChoice.Load().(string); family != "" {
		t.Font = family
	} else if runtime.GOOS == "windows" {
		t.Font = "Segoe UI, Microsoft YaHei UI, Noto Sans SC"
	}
	t.FontSize = model.DefaultFontSize * fontScale()
	return &t
}

func (a *workspace) applyTheme(cfg model.Settings) {
	c := ui.Current()
	if c == nil {
		return
	}
	rememberTheme(cfg)
	switch cfg.Theme {
	case "浅色":
		c.SetTheme(borderless(cursorPalette(false)))
	case "深色":
		c.SetTheme(borderless(cursorPalette(true)))
	default:
		c.SetThemes(borderless(cursorPalette(false)), borderless(cursorPalette(true)))
	}
	w := int(fontWeightChoice.Load())
	if w < 100 || w > 900 {
		w = 400
	}
	c.Root().Style(s.FontWeight(s.Weight(w)))
}

// applyWindowMaterial keeps the native window material active on platforms
// that provide one. Windows needs the window created with a material before
// it can be enabled later, so framed windows always reserve that capability.
func (a *workspace) applyWindowMaterial(w *mygo.Window) {
	if w == nil || w.IsDestroyed() {
		return
	}
	material := mygo.VibrancyNone
	if a.cfg.Peek().Material == "system" && (runtime.GOOS == "darwin" || runtime.GOOS == "windows") {
		if !mygo.Theme.Preferences().ReduceTransparency {
			material = mygo.VibrancySidebar
		}
	}
	w.SetVibrancy(material)
}

func (a *workspace) applyWindowMaterials() {
	a.applyWindowMaterial(a.win.Load())
	a.applyWindowMaterial(a.setWin)
}

// sidebarMaterial uses the platform material when available and a native UI
// shader surface otherwise. The shader samples what the window drew beneath
// the sidebar, so it works on Linux and on systems with reduced transparency.
func sidebarMaterial(el ui.Element, vibrant ui.Reader[bool], mode string, pal *palette) ui.Element {
	el.Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(pal.sidebar)
	}))
	return el.MaterialFunc(func() ui.Material {
		switch mode {
		case "none":
			return nil
		case "system":
			if vibrant.Get() {
				return nil
			}
		}
		return glass.Glass{Clarity: 0.35}
	})
}

// The frame around the pane shares the sidebar's window background.
func windowBackground(pal *palette) {
	c := ui.Current()
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(paneGap)).DragWindow()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(pal.base)
	}))
}

// raised lifts a surface off what is under it a little: the card, the
// selected row, buttons.
func raised(e ui.Element, pal *palette) ui.Element {
	if pal.dark {
		return darkShadow(litEdge(e, pal))
	}
	return e.Style(
		s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: pal.cardShadow}),
		s.Shadow(s.BoxShadow{X: 0, Y: 1, Blur: 6, Spread: 0, Color: pal.cardShadow2}),
	)
}

// Opaque stops keep a focused list's native accent from showing through.
func (pal *palette) selectionFill() s.Attr {
	return ui.GradientFill(ui.LinearGradient{
		Angle: 105,
		From:  pal.rowSelected,
		To:    pal.rowSelectedInactive,
	})
}

// menu lifts a menu as macOS 27 does.
func menu(e ui.Element, pal *palette) ui.Element {
	if pal.dark {
		return e.Style(
			s.Background(pal.popover),
			s.Shadow(
				s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 1, Color: s.RGBA(255, 255, 255, 0.12), Inset: true},
				s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: s.RGBA(0, 0, 0, 0.25)},
				s.BoxShadow{X: 0, Y: 4, Blur: 16, Spread: 0, Color: s.RGBA(0, 0, 0, 0.4)},
			),
		)
	}
	return e.Style(
		ui.GradientFill(ui.LinearGradient{Angle: 180, From: s.Hex("#fbfbfb"), To: s.Hex("#f4f4f5")}),
		s.Shadow(
			s.BoxShadow{X: 0, Y: 1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.9), Inset: true},
			s.BoxShadow{X: 0, Y: -1, Blur: 0, Spread: 0, Color: s.RGBA(255, 255, 255, 0.9), Inset: true},
			s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.3), Inset: true},
			s.BoxShadow{X: 0, Y: 5, Blur: 10, Spread: 0, Color: s.RGBA(0, 0, 0, 0.22)},
		),
	)
}

func menuStyle(e ui.Element, pal *palette) ui.Element { return menu(e, pal) }

// floating lifts a surface above the window: dialogs, popovers.
func floating(e ui.Element, pal *palette) ui.Element {
	if pal.dark {
		return darkShadow(litEdge(e, pal)).Style(s.Shadow(s.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: 0, Color: pal.floatShadow}))
	}
	return e.Style(s.Shadow(
		s.BoxShadow{X: 0, Y: 1, Blur: 3, Spread: 0, Color: pal.cardShadow},
		s.BoxShadow{X: 0, Y: 16, Blur: 40, Spread: 0, Color: pal.floatShadow},
	))
}

// litEdge draws a dark surface's edge as if lit from above.
func litEdge(e ui.Element, pal *palette) ui.Element {
	return e.Style(
		s.BorderWidth(1),
		s.BorderColor(pal.text.Alpha(0.12)),
		ui.BorderGradient(ui.LinearGradient{Angle: 180, From: pal.text.Alpha(0.18), To: pal.text.Alpha(0.06)}),
	)
}

// darkShadow is the surface shadow in the dark: three tight layers.
func darkShadow(e ui.Element) ui.Element {
	return e.Style(s.Shadow(
		s.BoxShadow{X: 0, Y: 1, Blur: 1, Spread: 0, Color: s.RGBA(0, 0, 0, 0.2)},
		s.BoxShadow{X: 0, Y: 2, Blur: 2, Spread: -1, Color: s.RGBA(0, 0, 0, 0.2)},
		s.BoxShadow{X: 0, Y: 4, Blur: 6, Spread: -3, Color: s.RGBA(0, 0, 0, 0.24)},
	))
}

// face styles a control's face: see palette.control.
func face(e ui.Element, pal *palette, bg s.Color) ui.Element {
	if pal.controlShadow {
		e.Style(s.Background(bg))
		return e.Style(s.Shadow(
			s.BoxShadow{X: 0, Y: 0.5, Blur: 1.5, Spread: 0, Color: s.RGBA(0, 0, 0, 0.13)},
			s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.05)},
		))
	}
	e.Style(s.Background(bg))
	return darkShadow(litEdge(e, pal))
}
