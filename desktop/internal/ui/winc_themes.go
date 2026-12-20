// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	s "github.com/egoist/mygo/style"
)

// Cursor Light and Cursor Night are the app's two themes: light and dark
// are all the user switches. The light tokens come from Winc's user theme
// file (based on sky); the night tokens come from the Cursor Night Ghostty
// theme (github.com/realzhangshen/ghostty-cursor-theme). Each keeps its
// base tokens, and palette derives the app's colors the way Winc derives
// its own palette.

// wincTokens are the base colors of a theme.
type wincTokens struct {
	dark       bool
	frame      s.Color
	card       s.Color
	popup      s.Color
	text       s.Color
	textMuted  s.Color
	textDim    s.Color
	accent     s.Color
	accentFill s.Color
	selection  s.Color
	err        s.Color
	warn       s.Color
	success    s.Color
}

func hx(rgb uint32) s.Color {
	return s.RGBA(uint8(rgb>>16), uint8(rgb>>8), uint8(rgb), 1)
}

func tokens(dark bool, frame, card, popup, text, muted, dim, accent, fill, selection, err, warn, success uint32) wincTokens {
	return wincTokens{
		dark: dark, frame: hx(frame), card: hx(card), popup: hx(popup),
		text: hx(text), textMuted: hx(muted), textDim: hx(dim),
		accent: hx(accent), accentFill: hx(fill), selection: hx(selection),
		err: hx(err), warn: hx(warn), success: hx(success),
	}
}

var (
	cursorLightPalette = tokens(false,
		0xEDEDED, 0xFFFFFF, 0xFCFCFC, 0x1C1C1C, 0x575757, 0xADADAD,
		0x085AB2, 0x1680F3, 0xEDEDED, 0xAD1F2A, 0xC14C00, 0x00723E,
	).palette()
	cursorNightPalette = tokens(true,
		0x181713, 0x1E1D19, 0x25231E, 0xD5D3C8, 0xA6A49A, 0x88877F,
		0x90B2D6, 0x4A73A6, 0x3D3B33, 0xD49289, 0xC8B16A, 0x93BA88,
	).palette()
)

// cursorPalette returns the app palette for the appearance shown.
func cursorPalette(dark bool) *palette {
	if dark {
		return &cursorNightPalette
	}
	return &cursorLightPalette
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
	group := t.card.Mix(ink, pick(0.035, 0.03))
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
		dark:                dark,
		base:                group,
		sidebar:             group,
		text:                t.text,
		textMuted:           t.textMuted,
		textFaint:           t.textDim,
		rowHover:            ink.Alpha(pick(0.05, 0.045)),
		rowSelected:         selected,
		rowSelectedInactive: t.card.Mix(ink, pick(0.12, 0.07)),
		rowSelBorder:        ink.Alpha(pick(0.07, 0.09)),
		rowShadow:           black.Alpha(pick(0.25, 0.08)),

		card:          t.card,
		cardBorder:    group,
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
		chip:          group,
		search:        t.card.Mix(ink, pick(0.07, 0.075)),

		attention:  t.warn,
		attnSoft:   t.warn.Alpha(0.15),
		done:       t.text,
		onDone:     onDone,
		danger:     t.err,
		success:    t.success,
		accent:     t.accent,
		accentFill: t.accentFill,

		overlay:   black.Alpha(pick(0.4, 0.08)),
		popover:   t.popup,
		kbd:       ink.Alpha(pick(0.06, 0.04)),
		kbdBorder: ink.Alpha(pick(0.1, 0.09)),
	}
}
