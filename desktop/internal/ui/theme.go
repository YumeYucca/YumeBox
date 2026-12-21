// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"sync/atomic"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/resources"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/layout"
)

var (
	iconPNG, _ = resources.Files.ReadFile("icon.png")
	icon       = mustDecodeBitmap(iconPNG)

	wordmarkLight = loadBitmap("yumebox-wordmark.png")
	wordmarkDark  = loadBitmap("yumebox-wordmark-dark.png")
	homeArtwork   = loadBitmap("home-banner.jpg")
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

// palette is the app's small set of named colors, derived from the active
// Lobe UI token set. New UI code should use theme.TokensOf instead.
type palette struct {
	dark                bool
	base                ui.Color
	sidebar             ui.Color
	text                ui.Color
	textMuted           ui.Color
	textFaint           ui.Color
	rowHover            ui.Color
	rowSelected         ui.Color
	rowSelectedInactive ui.Color
	card                ui.Color
	cardBorder          ui.Color
	control             ui.Color
	controlHover        ui.Color
	divider             ui.Color
	chip                ui.Color
	attention           ui.Color
	danger              ui.Color
	success             ui.Color
	accent              ui.Color
	accentFill          ui.Color
	accentHover         ui.Color
	onAccent            ui.Color
	overlay             ui.Color
	popover             ui.Color
}

var (
	fontChoice        atomic.Value
	fontWeightChoice  atomic.Int64
	fontSizeChoice    atomic.Int64
	activeThemeSource atomic.Value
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

func (a *workspace) applyTheme(cfg model.Settings) {
	c := appCtx
	if c == nil {
		return
	}
	rememberTheme(cfg)
	a.themeSource(cfg.Theme)
	c.SetTheme(currentLobeConfig().Theme(mygo.Theme.IsDark()))
	w := int(fontWeightChoice.Load())
	if w < 100 || w > 900 {
		w = 400
	}
	c.Root().FontWeight(w)
}

// backdrop paints the window surface behind the sidebar and content pane.
func backdrop(pal *palette) {
	c := appCtx
	bg := pal.base
	if c.Vibrancy() {
		bg = bg.Alpha(0.82)
	}
	c.Root().Background(bg)
}

func windowPane(pal *palette) ui.Element {
	return layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockOutlined}).
		Grow(1).MinWidth(0).MinHeight(0).Radius(workspaceCardRadius).Border(1, pal.cardBorder).Clip()
}
