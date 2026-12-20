// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"math"

	"github.com/egoist/mygo/ui"
)

// Winc's built-in themes, ported from its winc-theme crate: two light and
// dark Winc themes, the editor themes and the veil themes for wallpaper.
// Each keeps its base tokens; palette is derived the way Winc derives its
// own palette, and the preview paints a miniature of the app from the
// same tokens.

const (
	wincDefaultLight = "cursor-light"
	wincDefaultDark  = "winc-night"
)

// wincTokens are the base colors of a Winc theme.
type wincTokens struct {
	dark       bool
	tintedTab  bool
	frame      ui.Color
	card       ui.Color
	popup      ui.Color
	text       ui.Color
	textMuted  ui.Color
	textDim    ui.Color
	accent     ui.Color
	accentFill ui.Color
	selection  ui.Color
	err        ui.Color
	warn       ui.Color
	git        [5]ui.Color
	syntax     [10]ui.Color
}

type wincTheme struct {
	id     string
	name   string
	dark   bool
	tokens wincTokens
	pal    palette
}

func hx(rgb uint32) ui.Color {
	return ui.RGBA(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb), 1)
}

func gitColors(a, b, c, d, e uint32) [5]ui.Color {
	return [5]ui.Color{hx(a), hx(b), hx(c), hx(d), hx(e)}
}

func syntaxColors(a, b, c, d, e, f, g, h, i, j uint32) [10]ui.Color {
	return [10]ui.Color{hx(a), hx(b), hx(c), hx(d), hx(e), hx(f), hx(g), hx(h), hx(i), hx(j)}
}

func tokens(dark, tinted bool, frame, card, popup, text, muted, dim, accent, fill, selection, err, warn uint32, git [5]ui.Color, syntax [10]ui.Color) wincTokens {
	return wincTokens{
		dark: dark, tintedTab: tinted,
		frame: hx(frame), card: hx(card), popup: hx(popup),
		text: hx(text), textMuted: hx(muted), textDim: hx(dim),
		accent: hx(accent), accentFill: hx(fill), selection: hx(selection),
		err: hx(err), warn: hx(warn), git: git, syntax: syntax,
	}
}

var wincThemeList = []wincTheme{
	{
		// The user's Winc theme file, based on sky.
		id: "cursor-light", name: "Cursor Light", dark: false,
		tokens: tokens(false, true, 0xEDEDED, 0xFFFFFF, 0xFCFCFC, 0x1C1C1C, 0x575757, 0xADADAD, 0x085AB2, 0x1680F3, 0xEDEDED, 0xAD1F2A, 0xC14C00,
			gitColors(0xAA6300, 0x00723E, 0xAD1F2A, 0xD5441B, 0x00723E),
			syntaxColors(0x1C1C1C, 0x8E1921, 0x054991, 0x7547D0, 0x881551, 0x777777, 0xC14C00, 0x8E1921, 0x054991, 0x7547D0)),
	},
	{
		id: "winc-day", name: "Winc 晴昼", dark: false,
		tokens: tokens(false, true, 0xE9EBEF, 0xFBFBFC, 0xFFFFFF, 0x24272E, 0x5C6370, 0x9AA0AB, 0x2B66D2, 0x2B66D2, 0xC9DCFA, 0xC2373A, 0x9A6200,
			gitColors(0x2B66D2, 0x16805F, 0xC4432F, 0xA43F98, 0xB33959),
			syntaxColors(0x24272E, 0xA43E3A, 0x156686, 0x1D691A, 0x58309D, 0x6B717D, 0x0A59CA, 0x574504, 0x7E2166, 0x0A59CA)),
	},
	{
		id: "winc-paper", name: "Winc 宣纸", dark: false,
		tokens: tokens(false, true, 0xEAE6DE, 0xF7F4EE, 0xFCFAF6, 0x2A2824, 0x5F5A52, 0x9C968C, 0x2A62C8, 0x2A62C8, 0xD6E0EE, 0xBB3434, 0x935C00,
			gitColors(0x2A62C8, 0x157A5A, 0xBC402C, 0x9D3B92, 0xAD3655),
			syntaxColors(0x2A2824, 0x9C3934, 0x12607E, 0x1B6318, 0x542D96, 0x6A665E, 0x0954C0, 0x524000, 0x781E5F, 0x0954C0)),
	},
	{
		id: "sky", name: "晴空", dark: false,
		tokens: tokens(false, true, 0xEBECF0, 0xFFFFFF, 0xFFFFFF, 0x1E1F22, 0x6C707E, 0xA8ADBD, 0x3574F0, 0x3574F0, 0xA6D2FF, 0xE55765, 0xC27D04,
			gitColors(0x3A6FD8, 0x3E8F48, 0x8C8F99, 0xD5441B, 0x3E8F48),
			syntaxColors(0x080808, 0x0033B3, 0x871094, 0x057414, 0x1750EB, 0x767676, 0x00627A, 0x736207, 0x871094, 0x0033B3)),
	},
	{
		id: "paper", name: "素纸", dark: false,
		tokens: tokens(false, false, 0xF0F0F0, 0xFFFFFF, 0xFFFFFF, 0x3B3B3B, 0x6E6E6E, 0xA0A0A0, 0x005FB8, 0x005FB8, 0xADD6FF, 0xC72E0F, 0xBF8803,
			gitColors(0x1F7ACC, 0x388A34, 0xD1402E, 0xAD0707, 0x388A34),
			syntaxColors(0x1F1F1F, 0x0000FF, 0x1F6B82, 0xA31515, 0x06724A, 0x008000, 0x795E26, 0xA500CE, 0x001080, 0x005FB8)),
	},
	{
		id: "vermilion", name: "朱砂", dark: false,
		tokens: tokens(false, false, 0xEFF2F5, 0xFFFFFF, 0xFFFFFF, 0x1F2328, 0x656D76, 0x8C959F, 0x0969DA, 0x1F883D, 0xB6DCFF, 0xCF222E, 0x9A6700,
			gitColors(0x0969DA, 0x1A7F37, 0xCF222E, 0xBC4C00, 0x1A7F37),
			syntaxColors(0x1F2328, 0xC11F2A, 0x953800, 0x0A3069, 0x0550AE, 0x6E7781, 0x7547C9, 0x116329, 0x0550AE, 0x0A3069)),
	},
	{
		id: "mist", name: "晨雾", dark: false,
		tokens: tokens(false, false, 0xE8E8E9, 0xFAFAFA, 0xFFFFFF, 0x383A42, 0x696C77, 0xA0A1A7, 0x4078F2, 0x4078F2, 0xE5E5E6, 0xE45649, 0xC18401,
			gitColors(0x4078F2, 0x50A14F, 0xE45649, 0xC18401, 0x50A14F),
			syntaxColors(0x383A42, 0xA325A1, 0x825800, 0x336C33, 0x9A4900, 0x737378, 0x2F5BBB, 0x016693, 0xA73D33, 0x2F5BBB)),
	},
	{
		id: "veil-snow", name: "雪幕", dark: false,
		tokens: tokens(false, true, 0xEDEFF2, 0xFCFCFD, 0xFFFFFF, 0x14171C, 0x4C5462, 0x717986, 0x194DA8, 0x194DA8, 0xC4D8F7, 0x831C16, 0x5E3D00,
			gitColors(0x194DA8, 0x0F5D3E, 0x942D19, 0x84288F, 0x0F5D3E),
			syntaxColors(0x14171C, 0x70310A, 0x064B4E, 0x164D2A, 0x602E76, 0x565E6B, 0x14408A, 0x574000, 0x792441, 0x14408A)),
	},
	{
		id: "veil-linen", name: "纱幕", dark: false,
		tokens: tokens(false, true, 0xF0ECE4, 0xFDFBF7, 0xFFFFFF, 0x1C1814, 0x574E42, 0x7D7365, 0x7C4307, 0x7C4307, 0xF0DDBF, 0x801F16, 0x5E3D00,
			gitColors(0x225097, 0x305C26, 0x90321C, 0x82317C, 0x305C26),
			syntaxColors(0x1C1814, 0x742D0B, 0x164B48, 0x334A13, 0x6A2D5C, 0x655C4F, 0x5C3E00, 0x1F437B, 0x7B2435, 0x5C3E00)),
	},
	{
		id: "winc-night", name: "Winc 夜航", dark: true,
		tokens: tokens(true, true, 0x15171C, 0x1B1E24, 0x23272E, 0xD4D8DF, 0x959CA8, 0x656C78, 0x78AEF2, 0x3D6FC4, 0x2C4468, 0xF07F7F, 0xE2BA6A,
			gitColors(0x72A7EC, 0x5FBFA0, 0xEB7F6C, 0xD898E0, 0xEB91A7),
			syntaxColors(0xD4D8DF, 0xD7915C, 0x6DDAD6, 0x75B18B, 0xC28EC4, 0x7F8796, 0x6FB7F0, 0xE4CF7A, 0xF9AEB9, 0x78AEF2)),
	},
	{
		id: "winc-slate", name: "Winc 远山", dark: true,
		tokens: tokens(true, true, 0x1E2127, 0x252930, 0x2C3038, 0xCED3DB, 0x99A0AC, 0x6C7380, 0x7DB2F2, 0x4472C2, 0x35496B, 0xF08585, 0xE2BD70,
			gitColors(0x78ABEC, 0x66C2A5, 0xEC8573, 0xDA9DE2, 0xEF98AB),
			syntaxColors(0xCED3DB, 0xDB9763, 0x72DCD8, 0x7DB892, 0xC895CA, 0x8A92A0, 0x76BCF2, 0xE6D282, 0xF9B3BE, 0x9ECBFF)),
	},
	{
		id: "ink", name: "墨蓝", dark: true,
		tokens: tokens(true, true, 0x101114, 0x181A1E, 0x212328, 0xDFE1E5, 0x8C9098, 0x5F636B, 0x548AF7, 0x3574F0, 0x214283, 0xF75464, 0xF2C55C,
			gitColors(0x6C9FE8, 0x73BD79, 0x868A91, 0xE06C75, 0x73BD79),
			syntaxColors(0xBCBEC4, 0xCF8E6D, 0xC77DBB, 0x6AAB73, 0x2AACB8, 0x7A7E85, 0x56A8F5, 0xB3AE60, 0xC77DBB, 0x548AF7)),
	},
	{
		id: "ember", name: "炭火", dark: true,
		tokens: tokens(true, true, 0x313335, 0x2B2B2B, 0x3C3F41, 0xBBBBBB, 0x8C8C8C, 0x666666, 0x589DF6, 0x365880, 0x214283, 0xFF6B68, 0xBBB529,
			gitColors(0x6897BB, 0x629755, 0x6C6C6C, 0xD5756C, 0x629755),
			syntaxColors(0xA9B7C6, 0xCC7832, 0x9876AA, 0x6A8759, 0x6897BB, 0x808080, 0xFFC66D, 0xBBB529, 0x9876AA, 0x589DF6)),
	},
	{
		id: "midnight", name: "深夜", dark: true,
		tokens: tokens(true, false, 0x181A1C, 0x121514, 0x1E2022, 0xC0C2C1, 0x8C8E90, 0x5E6163, 0x3FA2CC, 0x2A7BA3, 0x264F78, 0xF48771, 0xCCA700,
			gitColors(0x4F9FD6, 0x73C991, 0xE5534B, 0xE4676B, 0x73C991),
			syntaxColors(0xCCCCCC, 0x569CD6, 0x4EC9B0, 0xCE9178, 0xB5CEA8, 0x6A9955, 0xDCDCAA, 0xC586C0, 0x9CDCFE, 0x3FA2CC)),
	},
	{
		id: "dusk", name: "暮紫", dark: true,
		tokens: tokens(true, false, 0x1E2227, 0x282C34, 0x2F343E, 0xABB2BF, 0x929BAB, 0x737D8F, 0x61AFEF, 0x4D78CC, 0x3E4451, 0xE06C75, 0xE5C07B,
			gitColors(0x61AFEF, 0x98C379, 0xE06C75, 0xD19A66, 0x98C379),
			syntaxColors(0xABB2BF, 0xC678DD, 0xE5C07B, 0x98C379, 0xD19A66, 0x8993A5, 0x61AFEF, 0x56B6C2, 0xE06C75, 0x61AFEF)),
	},
	{
		id: "veil-night", name: "夜幕", dark: true,
		tokens: tokens(true, true, 0x0A0B0D, 0x101114, 0x1C1E23, 0xF4F5F8, 0xA8AFBC, 0x828995, 0x8DBBFF, 0x3A6FCC, 0x2B4A78, 0xFFBFBF, 0xF1C97B,
			gitColors(0x90BCF6, 0x66D0A8, 0xF7A494, 0xE4A2EA, 0x66D0A8),
			syntaxColors(0xF4F5F8, 0xF5C5A1, 0x7FE3DE, 0xA3DBB3, 0xE3C4E8, 0xA2A9B6, 0xA4D4FF, 0xF0D987, 0xFFBDC8, 0x8DBBFF)),
	},
	{
		id: "veil-umber", name: "檀幕", dark: true,
		tokens: tokens(true, true, 0x0D0B09, 0x14110E, 0x221D18, 0xF8F5EF, 0xB8AD9E, 0x91877A, 0xF0B463, 0x9A5E14, 0x4A3A22, 0xFFBFB7, 0xF2C96D,
			gitColors(0x92BDEF, 0x8FCB8A, 0xF5A691, 0xE2A6DA, 0x8FCB8A),
			syntaxColors(0xF8F5EF, 0xF6C4A6, 0x9FDACB, 0xC1D79D, 0xEAC4DA, 0xB0A89C, 0xF2CE7A, 0xB7D1F2, 0xF7C3B6, 0xF0B463)),
	},
}

var wincThemeByID = map[string]*wincTheme{}

func init() {
	for i := range wincThemeList {
		theme := &wincThemeList[i]
		theme.pal = theme.tokens.palette()
		wincThemeByID[theme.id] = theme
	}
}

func wincThemesFor(dark bool) []*wincTheme {
	var list []*wincTheme
	for i := range wincThemeList {
		if wincThemeList[i].dark == dark {
			list = append(list, &wincThemeList[i])
		}
	}
	return list
}

// themeFor returns the theme with id for the appearance, the default theme
// of that appearance when id is unknown.
func themeFor(id string, dark bool) *wincTheme {
	if theme, ok := wincThemeByID[id]; ok && theme.dark == dark {
		return theme
	}
	if dark {
		return wincThemeByID[wincDefaultDark]
	}
	return wincThemeByID[wincDefaultLight]
}

// palette derives the app's palette from a theme's base colors the way
// Winc derives its own: lightness layers mixed onto the card, hover and
// selection from the accent, and hairline edges from the text's ink.
func (t wincTokens) palette() palette {
	dark := t.dark
	ink := hx(0xFFFFFF)
	if !dark {
		ink = hx(0x000000)
	}
	black := hx(0x000000)
	white := hx(0xFFFFFF)
	pick := func(darkValue, lightValue float32) float32 {
		if dark {
			return darkValue
		}
		return lightValue
	}
	selected := t.card.Mix(t.accentFill, pick(0.32, 0.16))
	control := t.card
	if dark {
		control = t.popup
	}
	onDone := white
	if dark {
		onDone = t.card
	}
	return palette{
		dark:         dark,
		base:         t.frame,
		sidebar:      t.card,
		text:         t.text,
		textMuted:    t.textMuted,
		textFaint:    t.textDim,
		rowHover:     ink.Alpha(pick(0.05, 0.045)),
		rowSelected:  selected,
		rowSelBorder: ink.Alpha(pick(0.07, 0.09)),
		rowShadow:    black.Alpha(pick(0.25, 0.08)),

		card:          t.card,
		cardBorder:    t.card.Mix(ink, pick(0.07, 0.09)),
		cardShadow:    black.Alpha(pick(0.35, 0.14)),
		cardShadow2:   black.Alpha(pick(0.2, 0.07)),
		floatShadow:   black.Alpha(pick(0.45, 0.14)),
		cardDim:       t.card.Mix(ink, 0.03),
		edge:          ink.Alpha(pick(0.075, 0.06)),
		edgeHigh:      ink.Alpha(pick(0.11, 0.1)),
		veil:          t.frame.Alpha(pick(0.42, 0.28)),
		buttonBg:      t.accentFill,
		control:       control,
		controlHover:  control.Mix(ink, pick(0.06, 0.03)),
		controlShadow: !dark,
		controlLight:  ink.Alpha(0.09),
		divider:       ink.Alpha(pick(0.06, 0.07)),
		chip:          t.card.Mix(ink, pick(0.035, 0.03)),

		attention:  t.warn,
		attnSoft:   t.warn.Alpha(0.15),
		done:       t.text,
		onDone:     onDone,
		danger:     t.err,
		accent:     t.accent,
		accentFill: t.accentFill,

		overlay:   black.Alpha(pick(0.4, 0.08)),
		popover:   t.popup,
		kbd:       ink.Alpha(pick(0.06, 0.04)),
		kbdBorder: ink.Alpha(pick(0.1, 0.09)),
	}
}

// themeGrid lays out the themes of one appearance as Winc's settings do:
// four tiles a row, each a miniature window painted in the theme's own
// colors, its name below; the chosen tile wears the accent's ring.
func (a *workspace) themeGrid(c *ui.Context, pal *palette, field *string, dark bool) {
	winW, _ := c.Size()
	avail := min(float64(winW-212-48-32), 588)
	if avail < 240 {
		avail = 240
	}
	const gap, columns = 14, 4
	tileW := float32(math.Floor((avail - (columns-1)*gap) / columns))
	thumbH := float32(math.Round(float64(tileW * 0.625)))
	ui.Row(c).Wrap().Gap(gap).AlignItems(ui.Start).Children(func() {
		for _, theme := range wincThemesFor(dark) {
			theme := theme
			selected := *field == theme.id
			tile := ui.Column(c.Key("theme-" + theme.id)).Width(tileW).AlignItems(ui.Center).Gap(4).Cursor(ui.CursorPointer)
			hovered := tile.Hovered()
			ring := ui.Transparent
			if selected {
				ring = pal.accent
			} else if hovered {
				ring = pal.textMuted
			}
			tile.Children(func() {
				ui.Box(c).Width(tileW).Height(thumbH).Radius(8).Padding(2.5).Background(ring).Children(func() {
					gapBg := ui.Transparent
					if selected || hovered {
						gapBg = pal.chip
					}
					ui.Box(c).Grow(1).Radius(7).Padding(1).Background(gapBg).Children(func() {
						ui.Box(c).Grow(1).MinHeight(0).Radius(6).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
							drawThemePreview(p, r, theme)
						})
					})
				})
				ui.Row(c).Width(tileW).Center().Children(func() {
					ui.Text(c, a.tr(theme.name)).FontSize(11.5).TextColor(func() ui.Color {
						if selected {
							return pal.text
						}
						return pal.textMuted
					}()).SingleLine().Ellipsis("…").MaxWidth(tileW)
				})
			})
			if tile.Clicked() {
				*field = theme.id
			}
		}
	})
}

// drawThemePreview paints Winc's miniature window: a frame with a sidebar
// and an editor card, a file list with a chosen row, a tab and a few
// lines of syntax-colored code.
func drawThemePreview(p *ui.Painter, r ui.Rect, theme *wincTheme) {
	t := theme.tokens
	dark := t.dark
	ink := hx(0xFFFFFF)
	if !dark {
		ink = hx(0x000000)
	}
	mix := func(fg, bg ui.Color, v float32) ui.Color { return bg.Mix(fg, v) }
	selected := mix(t.accentFill, t.card, func() float32 {
		if dark {
			return 0.32
		}
		return 0.16
	}())
	inkMix := func(v float32) ui.Color { return mix(ink, t.card, v) }
	border := inkMix(func() float32 {
		if dark {
			return 0.07
		}
		return 0.09
	}())
	tabColor, tabFill, tabEdge := t.accentFill, float32(0.24), float32(0.6)
	if !t.tintedTab {
		tabColor = ink
		if dark {
			tabFill, tabEdge = 0.085, 0.14
		} else {
			tabFill, tabEdge = 0.04, 0.11
		}
	}
	tabBackground := mix(tabColor, t.card, tabFill)
	tabBorder := mix(tabColor, t.card, tabEdge)
	line := func(x, y, w, height float32, color ui.Color) {
		p.Fill(ui.Rect{X: x, Y: y, W: w, H: height}, color, height/2)
	}

	unit := r.H / 66
	bar := max(2*unit, 1.5)
	pitch := 6.5 * unit
	pad := float32(math.Round(float64(4 * unit)))
	radius := 3 * unit

	p.Fill(r, t.frame, 0)
	top := float32(math.Round(float64(8 * unit)))
	inner := ui.Rect{X: r.X + pad, Y: r.Y + top, W: r.W - 2*pad, H: r.H - top - pad}
	sideW := float32(math.Round(float64(inner.W * 0.3)))
	side := ui.Rect{X: inner.X, Y: inner.Y, W: sideW, H: inner.H}
	editor := ui.Rect{X: side.X + side.W + pad, Y: inner.Y, W: inner.X + inner.W - side.X - side.W - pad, H: inner.H}
	p.Fill(side, t.card, radius)
	p.Fill(editor, t.card, radius)

	// Window controls.
	for i := range 3 {
		d := 2.5 * unit
		p.Fill(ui.Rect{X: r.X + pad + unit + float32(i)*4.5*unit, Y: r.Y + 3*unit, W: d, H: d}, t.textDim.Alpha(0.6), d/2)
	}

	// File list: the third row is selected, one modified, one added.
	rows := [6]struct {
		w     float32
		color ui.Color
	}{
		{0.55, t.textMuted},
		{0.7, t.textMuted},
		{0.6, t.text},
		{0.75, t.git[0]},
		{0.5, t.textMuted},
		{0.65, t.git[1]},
	}
	for i, row := range rows {
		y := side.Y + 5*unit + float32(i)*pitch
		if i == 2 {
			p.Fill(ui.Rect{X: side.X + 2, Y: y - 2*unit, W: side.W - 4, H: bar + 4*unit}, selected, 1.5*unit)
		}
		indent := float32(0)
		if i > 0 {
			indent = 3 * unit
		}
		line(side.X+4*unit+indent, y, (side.W-10*unit)*row.w, bar, row.color)
	}

	// Tab bar: the current tab wears the theme's fill and edge.
	tab := ui.Rect{X: editor.X + 3*unit, Y: editor.Y + 3*unit, W: float32(math.Round(float64(editor.W * 0.34))), H: 7 * unit}
	p.Fill(tab, tabBorder, 2*unit)
	p.Fill(ui.Rect{X: tab.X + 0.5, Y: tab.Y + 0.5, W: tab.W - 1, H: tab.H - 1}, tabBackground, 2*unit)
	line(tab.X+3*unit, tab.Y+(tab.H-bar)/2, tab.W-6*unit, bar, t.text)

	// Code: gutter numbers on the left, syntax colors on the right; the
	// third line is current, the fifth one added.
	gutter := editor.X + 4*unit
	x0 := editor.X + 12*unit
	room := editor.X + editor.W - 4*unit - x0
	code := [6]struct {
		indent float32
		parts  []struct {
			color ui.Color
			w     float32
		}
	}{
		{0, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[5], 0.55}}},
		{0, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[1], 0.14}, {t.syntax[6], 0.28}, {t.syntax[0], 0.08}}},
		{0.1, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[1], 0.1}, {t.syntax[0], 0.12}, {t.syntax[3], 0.32}}},
		{0.1, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[8], 0.16}, {t.syntax[2], 0.2}}},
		{0.1, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[6], 0.2}, {t.syntax[4], 0.08}}},
		{0, []struct {
			color ui.Color
			w     float32
		}{{t.syntax[0], 0.06}}},
	}
	for i, row := range code {
		y := tab.Y + tab.H + 5*unit + float32(i)*pitch
		band := ui.Rect{X: editor.X, Y: y - 2*unit, W: editor.W, H: bar + 4*unit}
		number := t.textDim
		if i == 2 {
			p.Fill(band, inkMix(0.03), 0)
			number = t.textMuted
		} else if i == 4 {
			p.Fill(band, t.git[1].Alpha(0.28), 0)
			p.Fill(ui.Rect{X: gutter + 4*unit, Y: band.Y, W: unit, H: band.H}, t.git[1], 0)
			number = t.textMuted
		}
		// Gutter number and a small gap.
		line(gutter, y, 3*unit, bar, number.Alpha(0.7))
		x := x0 + row.indent*room
		for _, part := range row.parts {
			w := room * part.w
			line(x, y, w, bar, part.color)
			x += w + 2*unit
		}
	}
	// A faint edge keeps the preview separate from the group behind it.
	p.Stroke(r, border, 6, 1)
}
