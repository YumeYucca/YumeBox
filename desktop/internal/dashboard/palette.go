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

package dashboard

import (
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"sync/atomic"
)

// FontSize is set by Desktop preferences. Web uses the default scale.
var FontSize atomic.Int64

func fontPx(base float32) float32 {
	size := float32(FontSize.Load())
	if size <= 0 {
		size = model.DefaultFontSize
	}
	return base * size / model.DefaultFontSize
}

type Palette struct {
	Dark bool

	Frame      s.Color // window edges and settings sidebar
	Card       s.Color // windowPane, including its title bar
	CardBorder s.Color
	Panel      s.Color // content cards
	Group      s.Color // proxy group behind the node cards
	Stripe     s.Color
	Divider    s.Color

	Node         s.Color
	NodeHover    s.Color
	NodePressed  s.Color
	NodePing     s.Color
	NodePingText s.Color

	Text         s.Color
	TextMuted    s.Color
	TextFaint    s.Color
	RowHover     s.Color
	RowPressed   s.Color
	RowSelected  s.Color
	SelectionEnd s.Color

	Control        s.Color
	ControlHover   s.Color
	ControlPressed s.Color
	BorderHover    s.Color
	SwitchOff      s.Color

	Track        s.Color // toolbar and segmented controls
	TrackHover   s.Color
	TrackPressed s.Color
	TrackMuted   s.Color
	TabFill      s.Color
	TabText      s.Color
	ToolIcon     s.Color
	ToolActive   s.Color

	Accent        s.Color // text, icons and focus
	AccentFill    s.Color // solid fills and primary buttons
	AccentHover   s.Color
	AccentPressed s.Color
	OnAccent      s.Color // text, icons and knobs on accentFill

	Info      s.Color
	Danger    s.Color
	Attention s.Color
	Success   s.Color

	Overlay     s.Color
	Popover     s.Color
	CardShadow  s.Color
	FloatShadow s.Color
}

var (
	lightPalette = colors(false)
	darkPalette  = colors(true)
)

// Keep each pair together so a new surface or state has both appearances.
func colors(dark bool) Palette {
	pair := func(light, night string) s.Color {
		if dark {
			return s.Hex(night)
		}
		return s.Hex(light)
	}
	return Palette{
		Dark:       dark,
		Frame:      pair("#F7F7F7", "#2D2D31"),
		Card:       pair("#FFFFFF", "#202024"),
		CardBorder: pair("#E6E6E6", "#3B3B3E"),
		Panel:      pair("#F7F7F7", "#2D2D31"),
		Group:      pair("#F7F7F7", "#2D2D31"),
		Stripe:     pair("#F7F7F7", "#27272B"),
		Divider:    pair("#00000012", "#FFFFFF0F"),

		Node:         pair("#FFFFFF", "#3A3A3E"),
		NodeHover:    pair("#E9E9EB", "#3F3F43"),
		NodePressed:  pair("#E0E1E6", "#565659"),
		NodePing:     pair("#F0F0F3", "#3B3B40"),
		NodePingText: pair("#4E535A", "#BCBCC4"),

		Text:         pair("#1C1C1C", "#F3F3F5"),
		TextMuted:    pair("#575757", "#BCBCC4"),
		TextFaint:    pair("#828287", "#9C9CA6"),
		RowHover:     pair("#0000000B", "#FFFFFF0D"),
		RowPressed:   pair("#1C1C1C1A", "#F3F3F51A"),
		RowSelected:  pair("#E4E4E4", "#444447"),
		SelectionEnd: pair("#EDEDED", "#38383D"),

		Control:        pair("#FFFFFF", "#2C2C30"),
		ControlHover:   pair("#F7F7F7", "#39393C"),
		ControlPressed: pair("#EAEAEA", "#444447"),
		BorderHover:    pair("#B8B8B8", "#656568"),
		SwitchOff:      pair("#8F8F8F", "#727272"),

		Track:        pair("#F1F1F1", "#303033"),
		TrackHover:   pair("#EAEAEA", "#39393C"),
		TrackPressed: pair("#E4E4E4", "#444447"),
		TrackMuted:   pair("#86868B", "#ADADB5"),
		TabFill:      pair("#FFFFFF", "#48484A"),
		TabText:      pair("#1D1D1F", "#F3F3F5"),
		ToolIcon:     pair("#5C5C5E", "#BCBCC4"),
		ToolActive:   pair("#30811E", "#69D4DE"),

		Accent:        pair("#085AB2", "#80C0FF"),
		AccentFill:    pair("#111111", "#F5F5F5"),
		AccentHover:   pair("#2B2B2B", "#E3E3E3"),
		AccentPressed: pair("#3C3C3C", "#D8D8D8"),
		OnAccent:      pair("#FFFFFF", "#111111"),

		Info:      pair("#0665C9", "#69B2FF"),
		Danger:    pair("#AD1F2A", "#FF8079"),
		Attention: pair("#C14C00", "#F5B454"),
		Success:   pair("#00723E", "#69D4DE"),

		Overlay:     pair("#00000014", "#00000066"),
		Popover:     pair("#FCFCFC", "#2C2C30"),
		CardShadow:  pair("#00000024", "#00000059"),
		FloatShadow: pair("#00000024", "#00000073"),
	}
}

func Colors(dark bool) *Palette {
	if dark {
		return &darkPalette
	}
	return &lightPalette
}

func workspaceRule(pal *Palette) ui.Element { return ui.Divider().Style(s.Background(pal.Divider)) }

func (pal *Palette) toolButton() s.Attr {
	return s.Of(
		s.Background(pal.Track), s.TextColor(pal.ToolIcon),
		s.Hover(s.Background(pal.TrackHover)),
		s.Pressed(s.Background(pal.TrackPressed)),
		s.Disabled(s.Background(pal.Track), s.TextColor(pal.TextFaint)),
	)
}

func roundButton(pal *Palette, key, label string) ui.Element {
	return ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(30), s.Height(28), s.Radius(7), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(pal.TextMuted),
		s.Hover(s.Background(pal.RowHover), s.TextColor(pal.Text)),
		s.Pressed(s.Background(pal.RowPressed)),
		s.Disabled(s.TextColor(pal.TextFaint)),
	)
}

func WindowPane(pal *Palette) ui.Element {
	return ui.Column().Style(
		s.Grow(1), s.MinWidth(0), s.MinHeight(0),
		s.Background(pal.Card), s.BorderWidth(PaneBorder), s.BorderColor(pal.CardBorder),
		s.Radius(24), s.Overflow(s.Clip),
	)
}

// Built-in controls, tooltips and text selection follow the same palette.
func (pal *Palette) Theme() *ui.Theme {
	base := ui.LightTheme()
	if pal.Dark {
		base = ui.DarkTheme()
	}
	t := *base
	t.DisableAutoDimming = true
	t.Background = pal.Frame
	t.Surface = pal.Control
	t.SurfaceHover = pal.ControlHover
	t.SurfacePressed = pal.ControlPressed
	t.Border = pal.CardBorder
	t.BorderStrong = pal.BorderHover
	t.Text = pal.Text
	t.TextMuted = pal.TextMuted
	t.Accent = pal.AccentFill
	t.AccentHover = pal.AccentHover
	t.AccentPressed = pal.AccentPressed
	t.AccentText = pal.OnAccent
	t.InactiveAccent = pal.TextFaint
	t.Danger = pal.Danger
	t.Warning = pal.Attention
	t.Success = pal.Success
	t.Selection = pal.Text.Alpha(.18)
	t.Focus = pal.Accent
	t.Scrollbar = s.Transparent
	t.Inverse = pal.Text
	t.InverseText = pal.Card
	t.Radius = 8
	t.FontSize = model.DefaultFontSize
	return &t
}
