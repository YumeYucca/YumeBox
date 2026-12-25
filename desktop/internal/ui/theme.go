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
	"runtime"
	"sync/atomic"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/resources"

	"github.com/egoist/mygo"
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

// See PALETTE.md for the light and dark colors of each surface.
type palette struct {
	dark bool

	frame      s.Color // window edges and settings sidebar
	card       s.Color // windowPane, including its title bar
	cardBorder s.Color
	panel      s.Color // content cards
	group      s.Color // proxy group behind the node cards
	stripe     s.Color
	divider    s.Color

	node         s.Color
	nodeHover    s.Color
	nodePressed  s.Color
	nodePing     s.Color
	nodePingText s.Color

	text         s.Color
	textMuted    s.Color
	textFaint    s.Color
	rowHover     s.Color
	rowPressed   s.Color
	rowSelected  s.Color
	selectionEnd s.Color

	control        s.Color
	controlHover   s.Color
	controlPressed s.Color
	borderHover    s.Color
	switchOff      s.Color

	track        s.Color // toolbar and segmented controls
	trackHover   s.Color
	trackPressed s.Color
	trackMuted   s.Color
	tabFill      s.Color
	tabText      s.Color
	toolIcon     s.Color
	toolActive   s.Color

	accent        s.Color // text, icons and focus
	accentFill    s.Color // solid fills and primary buttons
	accentHover   s.Color
	accentPressed s.Color
	onAccent      s.Color // text, icons and knobs on accentFill

	info      s.Color
	danger    s.Color
	attention s.Color
	success   s.Color

	overlay     s.Color
	popover     s.Color
	cardShadow  s.Color
	floatShadow s.Color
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

func paletteFor() *palette {
	if ui.Current().Theme().Dark {
		return &darkPalette
	}
	return &lightPalette
}

func (pal *palette) selectionGradient() ui.LinearGradient {
	return ui.LinearGradient{Angle: 105, From: pal.rowSelected, To: pal.selectionEnd}
}

func (pal *palette) selectionFill() s.Attr {
	return ui.GradientFill(pal.selectionGradient())
}

// An opaque badge keeps the same contrast on a selected row or card.
func (pal *palette) badgeFill(ink s.Color) s.Color {
	return pal.panel.Mix(ink, .10)
}

// Built-in controls, tooltips and text selection follow the same palette.
func borderless(pal *palette) *ui.Theme {
	base := ui.LightTheme()
	if pal.dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.DisableAutoDimming = true
	t.Background = pal.frame
	t.Surface = pal.control
	t.SurfaceHover = pal.controlHover
	t.SurfacePressed = pal.controlPressed
	t.Border = pal.cardBorder
	t.BorderStrong = pal.borderHover
	t.Text = pal.text
	t.TextMuted = pal.textMuted
	t.Accent = pal.accentFill
	t.AccentHover = pal.accentHover
	t.AccentPressed = pal.accentPressed
	t.AccentText = pal.onAccent
	t.InactiveAccent = pal.textFaint
	t.Danger = pal.danger
	t.Warning = pal.attention
	t.Success = pal.success
	t.Selection = pal.text.Alpha(.18)
	t.Focus = pal.accent
	t.Scrollbar = s.Transparent
	t.Inverse = pal.text
	t.InverseText = pal.card
	t.Radius = 8
	if family, _ := fontChoice.Load().(string); family != "" {
		t.Font = family
	} else if runtime.GOOS == "windows" {
		t.Font = "Segoe UI, Microsoft YaHei UI, Noto Sans SC"
	}
	t.FontSize = model.DefaultFontSize * fontScale()
	return &t
}

type themeKey struct {
	theme      string
	font       string
	fontWeight int
	fontSize   int
}

func themeKeyFor(cfg model.Settings) themeKey {
	w := cfg.FontWeight
	if w < 100 || w > 900 {
		w = 400
	}
	size := cfg.FontSize
	if size < model.MinFontSize || size > model.MaxFontSize {
		size = model.DefaultFontSize
	}
	return themeKey{
		theme:      cfg.Theme,
		font:       cfg.Font,
		fontWeight: w,
		fontSize:   size,
	}
}

func (a *workspace) bindWindowTheme() {
	var applied themeKey
	var initialized bool
	ui.Effect(func() {
		cfg := a.cfg.Get()
		key := themeKeyFor(cfg)
		if initialized && key == applied {
			return
		}
		weightChanged := !initialized || key.fontWeight != applied.fontWeight
		initialized = true
		applied = key
		_ = ui.Untrack(func() bool { a.applyTheme(cfg, weightChanged); return true })
	})
}

func (a *workspace) applyTheme(cfg model.Settings, updateWeight bool) {
	c := ui.Current()
	if c == nil {
		return
	}
	rememberTheme(cfg)
	switch cfg.Theme {
	case "浅色":
		c.SetTheme(borderless(&lightPalette))
	case "深色":
		c.SetTheme(borderless(&darkPalette))
	default:
		c.SetThemes(borderless(&lightPalette), borderless(&darkPalette))
	}
	if updateWeight {
		w := int(fontWeightChoice.Load())
		if w < 100 || w > 900 {
			w = 400
		}
		c.Root().Style(s.FontWeight(s.Weight(w)))
	}
}

func supportsWindowMaterial() bool {
	return runtime.GOOS == "darwin" || runtime.GOOS == "windows"
}

func (a *workspace) applySettingsMaterial() {
	w := a.setWin
	if w == nil || w.IsDestroyed() {
		return
	}
	material := mygo.VibrancyNone
	if a.cfg.Peek().Material == "system" && supportsWindowMaterial() {
		if !mygo.Theme.Preferences().ReduceTransparency {
			material = mygo.VibrancySidebar
		}
	}
	w.SetVibrancy(material)
}

// The settings sidebar and exposed edges share one surface behind the opaque pane.
func settingsFrameMaterial() {
	c := ui.Current()
	vibrant := c.Vibrancy()
	c.Root().Style(s.Dynamic(func() s.Attr {
		if vibrant.Get() {
			return s.Background(s.Transparent)
		}
		return s.Background(paletteFor().frame)
	}))
}

func windowDragStrip() {
	ui.Box().Style(s.Position(s.Absolute), s.Left(0), s.Right(0), s.Top(0), s.Height(paneGap)).DragWindow()
}

// Only floating surfaces cast shadows. An inset edge leaves layout unchanged.
func floating(e ui.Element, pal *palette) ui.Element {
	return e.Style(s.Background(pal.popover), s.Shadow(
		s.BoxShadow{Spread: 1, Color: pal.cardBorder, Inset: true},
		s.BoxShadow{Y: 1, Blur: 3, Color: pal.cardShadow},
		s.BoxShadow{Y: 8, Blur: 24, Color: pal.floatShadow},
	))
}
