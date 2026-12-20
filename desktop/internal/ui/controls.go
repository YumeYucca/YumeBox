// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"slices"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
)

// kero's form controls, as macOS 27 draws its own: a pop-up button, its
// choice beside the up and down chevrons in a soft disc, which the whole
// button takes on as the pointer comes, opening its menu over itself with
// the current item, checked, on it; and a text field, rounded, with a faint
// stroke inside and the accent's glow around it while it has the focus.
var (
	updownIcon = glyph("lucide-chevrons-up-down")
	checkIcon  = glyph("lucide-check")
)

const (
	controlH  = 24 // the height of the regular controls
	popupH    = 28 // a pop-up button's, its disc 22
	menuPad   = 5
	menuItemH = 24
	menuTextX = 22
)

func popupFace(c *ui.Context, trig ui.Element, text string, open bool, pal *palette) {
	trig.Height(popupH).Padding(0, 3, 0, 10).Gap(6).Radius(popupH / 2).AlignItems(ui.Center).Cursor(ui.CursorDefault)
	tint := pal.text.Alpha(0.065)
	if pal.dark {
		tint = ui.RGBA(255, 255, 255, 0.09)
	}
	hover := trig.Hovered() || open
	bg, disc := ui.Transparent, tint
	switch {
	case open || trig.Pressed():
		bg, disc = tint.Mix(pal.text, 0.06), ui.Transparent
	case hover:
		bg, disc = tint, ui.Transparent
	}
	anim := ui.Animation{Duration: 120 * time.Millisecond}
	trig.Background(trig.AnimateColor("bg", bg, anim))
	trig.Children(func() {
		ui.Text(c, text).FontSize(13).TextColor(pal.text).SingleLine().Ellipsis("…").MinWidth(0).Shrink(1)
		d := ui.Box(c.Key("disc")).Size(22, 22).Radius(11).Center().Shrink(0)
		d.Background(d.AnimateColor("bg", disc, anim)).Children(func() {
			ui.Icon(c, updownIcon).Size(16, 16).TextColor(pal.text.Alpha(0.85))
		})
	})
}

// popup chooses *value among options, labeled by label, as a pop-up button
// no wider than width. It binds *value itself: the choice lands in it.
func popup[T comparable](c *ui.Context, key string, value *T, options []T, label func(T) string, width float32, pal *palette) ui.Element {
	sel := ui.SelectBase(c.Key(key), value)
	trig := sel.Trigger.MaxWidth(width)
	open := sel.Open()
	popupFace(c, trig, label(*value), open, pal)
	var spot ui.Element
	maxH := float32(0)
	if open {
		spot, maxH = menuSpot(c, key, trig.Bounds(), max(slices.Index(options, *value), 0), len(options))
	}
	sel.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).AttachTo(spot, ui.AnchorTopLeft, ui.AnchorTopLeft)
		menuWidths[key] = panel.Bounds().W
		over := panel.Hovered()
		ui.Scroll(c.Key("items")).MaxHeight(maxH - 2*menuPad).Children(func() {
			for _, o := range options {
				item := sel.Item(o)
				// As macOS's: the item under the pointer, or the one the
				// arrows moved to; none while the pointer is off the menu,
				// as the current item, highlighted as the menu opens, is
				// then.
				hi := item.Highlighted() && (item.Hovered() || !over && o != *value)
				menuRow(c, item, label(o), o == *value, hi, pal)
			}
		})
	})
	return trig
}

// menuWidths are the pop-up menus' widths as last shown, by key, which keep
// a menu that opens again in the window.
var menuWidths = map[string]float32{}

// menuSpot places the menu of a pop-up button, whose bounds are b, as
// macOS does: over the button, its current item, the at'th of n, on the
// button, its label on the button's; then moved into the window, where a
// menu too tall for it scrolls.
func menuSpot(c *ui.Context, key string, b ui.Rect, at, n int) (ui.Element, float32) {
	const edge = 8
	w, h := c.Size()
	maxH := h - 2*edge
	menuH := min(2*menuPad+float32(n)*menuItemH, maxH)
	y := b.Y - (menuPad + float32(at)*menuItemH + (menuItemH-popupH)/2)
	y = max(edge, min(y, h-edge-menuH))
	x := b.X - (menuPad + menuTextX - 10)
	if mw := max(menuWidths[key], b.W); x+mw > w-edge {
		x = w - edge - mw
	}
	x = max(edge, x)
	var spot ui.Element
	ui.Overlay(c, func() {
		spot = ui.Box(c.Key(key+"-spot")).Absolute().Left(x).Top(y).Size(0, 0).PassThrough()
	})
	return spot, maxH
}

// menuPanel styles a menu: rounded, lifted off the window.
func menuPanel(panel ui.Element, pal *palette) ui.Element {
	return menu(panel.Padding(menuPad).Radius(13), pal)
}

func menuRow(c *ui.Context, item ui.Element, label string, current, highlighted bool, pal *palette) {
	item.Height(menuItemH).Padding(0, 12, 0, 6).Gap(5).Radius(7).AlignItems(ui.Center)
	fg := pal.text
	if highlighted {
		item.Background(pal.accentFill)
		fg = ui.Hex("#ffffff")
	}
	item.TextColor(fg).Children(func() {
		mark := ui.Icon(c, checkIcon).Size(12, 12).Shrink(0)
		if !current {
			mark.Opacity(0)
		}
		ui.Text(c, label).FontSize(13).SingleLine().Ellipsis("…").MinWidth(0)
	})
}

// field styles a text field's frame, around its input.
func field(c *ui.Context, frame ui.Element, focused bool, pal *palette) ui.Element {
	frame.Height(controlH+2).Padding(0, 8).Gap(6).Radius(7).AlignItems(ui.Center)
	stroke := ui.RGBA(0, 0, 0, 0.13)
	bg := ui.Hex("#ffffff")
	if pal.dark {
		stroke, bg = ui.RGBA(255, 255, 255, 0.13), ui.RGBA(255, 255, 255, 0.06)
	}
	frame.Background(bg).InsetShadow(0, 0, 0, 1, stroke)
	glow := frame.Animate("glow", b2f(focused), 120*time.Millisecond)
	if glow > 0 {
		frame.Shadow(0, 0, 0, 3.5*glow, pal.accent.Alpha(0.32*glow)).InsetShadow(0, 0, 0, 1, pal.accent.Alpha(0.75*glow))
	}
	return frame
}

// textField edits *value in a field, returning its input, for Submitted,
// OnSubmit and Focused.
func textField(c *ui.Context, key string, value *string, placeholder string, width float32, pal *palette) ui.Element {
	var in ui.Element
	frame := ui.Row(c.Key(key)).Cursor(ui.CursorText)
	if width > 0 {
		frame.Width(width)
	} else {
		frame.Grow(1)
	}
	frame.Children(func() {
		// The input fills the field, its padding its own, so that a click
		// anywhere in the field lands in it.
		in = ui.TextInputBase(c.Key("in"), value).Grow(1).MinWidth(0).AlignSelf(ui.Stretch).Padding(0, 8).FontSize(13).Placeholder(placeholder).Label(placeholder)
	})
	field(c, frame, in.Focused(), pal).Padding(0)
	return in
}

// secureField is textField for a secret, returning its input.
func secureField(c *ui.Context, key string, value *string, placeholder string, width float32, pal *palette) ui.Element {
	var in ui.Element
	frame := ui.Row(c.Key(key)).Cursor(ui.CursorText)
	if width > 0 {
		frame.Width(width)
	} else {
		frame.Grow(1)
	}
	frame.Children(func() {
		in = ui.TextInputBase(c.Key("in"), value).Password().Grow(1).MinWidth(0).AlignSelf(ui.Stretch).Padding(0, 8).FontSize(13).Placeholder(placeholder).Label(placeholder)
	})
	field(c, frame, in.Focused(), pal).Padding(0)
	return in
}

// fieldBox is the older helper name for a text field's frame.
func fieldBox(c *ui.Context, key string, value *string, placeholder string, width float32, pal *palette) ui.Element {
	in := textField(c, key, value, placeholder, width, pal)
	return in
}

// slider sets *value between lo and hi, as macOS's slider: a thin track,
// the accent's up to a white knob, which the pointer and the arrows move.
func slider(c *ui.Context, key string, value *float64, lo, hi float64, width float32, pal *palette) ui.Element {
	const knobW, knobH, trackH = 20, 16, 4
	s := ui.SliderBase(c.Key(key), value, lo, hi).Width(width).Height(controlH).Padding(0, knobW/2).FocusRing(false)
	track := pal.text.Alpha(0.14)
	if pal.dark {
		track = ui.RGBA(255, 255, 255, 0.18)
	}
	f := float32(0)
	if hi > lo {
		f = float32((*value - lo) / (hi - lo))
	}
	f = min(max(f, 0), 1)
	held := s.Animate("held", b2f(s.Pressed()), 150*time.Millisecond)
	accent, dark, focus := pal.accent, pal.dark, s.FocusVisible()
	s.Draw(func(p *ui.Painter, r ui.Rect) {
		x0, x1 := r.X+knobW/2, r.X+r.W-knobW/2
		cy := r.Y + r.H/2
		x := x0 + (x1-x0)*f
		g := 1 + 0.35*held
		knob := ui.Rect{X: x - knobW*g/2, Y: cy - knobH*g/2, W: knobW * g, H: knobH * g}
		rad := knob.H / 2
		if held > 0 {
			// The lens lightens what is behind it, under the track.
			p.Fill(knob, ui.RGBA(255, 255, 255, 0.1*held), rad)
		}
		p.Fill(ui.Rect{X: x0 - trackH/2, Y: cy - trackH/2, W: x1 - x0 + trackH, H: trackH}, track, trackH/2)
		p.Fill(ui.Rect{X: x0 - trackH/2, Y: cy - trackH/2, W: x - x0 + trackH, H: trackH}, accent, trackH/2)
		face, rim, drop := ui.Hex("#ffffff"), ui.RGBA(0, 0, 0, 0.22), ui.RGBA(0, 0, 0, 0.14)
		if dark {
			face, rim, drop = ui.Hex("#e0e1e1"), ui.RGBA(0, 0, 0, 0.7), ui.RGBA(0, 0, 0, 0.3)
		}
		if held > 0 {
			p.Shadow(knob, rad, 0, 8, 14, -3, drop.Alpha(held))
		}
		if held < 1 {
			p.Shadow(knob, rad, 0, 0.5, 1, 0, ui.RGBA(0, 0, 0, 0.08*(1-held)))
			p.Shadow(knob, rad, 0, 1.5, 7, 0, ui.RGBA(0, 0, 0, 0.1*(1-held)))
			p.Fill(knob, face.Alpha(1-held), rad)
		}
		if held > 0 {
			p.Stroke(knob, rim.Alpha(held), rad, 1)
			p.Stroke(ui.Rect{X: knob.X + 1, Y: knob.Y + 1, W: knob.W - 2, H: knob.H - 2}, ui.RGBA(255, 255, 255, 0.25*held), rad-1, 1)
		}
		if focus {
			p.FocusRing(knob, [4]float32{rad, rad, rad, rad})
		}
	})
	return s
}

// toggle is the app's switch: a track that shows on and off alike, the
// accent's when on, with a knob that springs across. It returns the switch,
// for OnChange.
func toggle(c *ui.Context, on *bool, pal *palette) ui.Element {
	sw := ui.SwitchBase(c, on).Size(38, 22).Radius(11).Padding(2).Shrink(0)
	track := pal.text.Alpha(0.14)
	if pal.dark {
		track = ui.RGBA(255, 255, 255, 0.2)
	}
	if *on {
		track = pal.accentFill
	}
	sw.Background(sw.AnimateColor("track", track, ui.Animation{Duration: 150 * time.Millisecond}))
	x := sw.AnimateTo("knob", b2f(*on)*16, ui.Animation{Spring: ui.SpringOptions{Duration: 260 * time.Millisecond, Bounce: 0.15}})
	sw.Children(func() {
		ui.Box(c).Size(18, 18).Radius(9).Background(ui.Hex("#ffffff")).Translate(x, 0).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.22)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.06))
	})
	return sw
}

// groupTitle is a group's title.
func groupTitle(c *ui.Context, pal *palette, title string) {
	ui.Row(c).Padding(0, 4).Children(func() {
		ui.Text(c, title).FontSize(12).FontWeight(600).TextColor(pal.textMuted)
	})
}

// settingsGroup is a titled set of settings, on a soft panel.
func settingsGroup(c *ui.Context, pal *palette, title, note string, fn func()) {
	ui.Column(c).Gap(8).Children(func() {
		if title != "" {
			groupTitle(c, pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column(c).Radius(12).Background(pal.chip).Padding(4, 16).Children(fn)
		}
		if note != "" {
			ui.Text(c, note).FontSize(12).TextColor(pal.textFaint).LineHeight(1.4).Padding(0, 4)
		}
	})
}

// groupRows counts the rows of the group being built, so that a divider
// goes between them, as in macOS's Settings.
var groupRows int

// settingRow is a row of a group: a label, what it does, and its control.
func settingRow(c *ui.Context, pal *palette, label, detail string, control func()) {
	if groupRows++; groupRows > 1 {
		ui.Box(c).Height(1).Shrink(0).Background(pal.text.Alpha(0.07))
	}
	ui.Row(c.Key("row-"+label)).Padding(11, 0).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Grow(1).MinWidth(0).Gap(3).Children(func() {
			ui.Text(c, label).FontSize(13.5).TextColor(pal.text)
			if detail != "" {
				ui.Text(c, detail).FontSize(12).TextColor(pal.textMuted).LineHeight(1.35)
			}
		})
		ui.Row(c).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
	})
}

// segmented chooses one of ids into value, as macOS's segmented control
// shows it: a soft track, the choice a lighter fill raised a hair, thin
// separators between the others, and labels of one weight.
func segmented(c *ui.Context, key string, value *string, ids, labels []string) {
	segmentedIn(c, key, value, ids, labels, false)
}

// segmentedIn is segmented, across the width it has when fill is set, its
// segments sharing it.
func segmentedIn(c *ui.Context, key string, value *string, ids, labels []string, fill bool) {
	pal := paletteFor(c)
	i := max(slices.Index(ids, *value), 0)
	track, thumb := ui.RGBA(0, 0, 0, 0.06), ui.Hex("#ffffff")
	if pal.dark {
		track, thumb = ui.RGBA(255, 255, 255, 0.07), ui.RGBA(255, 255, 255, 0.2)
	}
	seg := ui.SegmentedBase(c.Key(key), &i, len(labels))
	if fill {
		seg.Track.FillWidth()
	}
	seg.Track.Height(24).Padding(2).Radius(7).Background(track).AlignItems(ui.Center).Children(func() {
		for n, label := range labels {
			if n > 0 {
				sep := ui.Box(c).Width(1).Height(12).Shrink(0)
				if n != i && n-1 != i {
					sep.Background(pal.text.Alpha(0.14))
				}
			}
			s := seg.Segment(n).FillHeight().Padding(0, 12).Radius(5).Center()
			if fill {
				s.Grow(float32(utf8.RuneCountInString(label))).Basis(0).MinWidth(0).Padding(0, 6)
			}
			if n == i {
				s.Background(thumb)
				if pal.dark {
					s.Shadow(0, 1, 1, 0, ui.RGBA(0, 0, 0, 0.25))
				} else {
					s.Shadow(0, 0.5, 1.5, 0, ui.RGBA(0, 0, 0, 0.16)).Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.04))
				}
			}
			s.Children(func() {
				ui.Text(c, label).FontSize(12.5).SingleLine().Ellipsis("…").MinWidth(0).TextColor(pal.text)
			})
		}
	})
	seg.Track.OnChange(func() { *value = ids[i] })
}

// iconButton is a quiet square button with an icon, as in a toolbar.
func iconButton(c *ui.Context, key string, svg *ui.SVG, label string, pal *palette, fn func()) {
	b := ui.ButtonBase(c.Key(key)).Size(28, 26).Radius(6).Center().TextColor(pal.textMuted).Label(label).Tooltip(label)
	if b.Pressed() {
		b.Background(pal.rowHover.Alpha(0.12))
	} else if b.Hovered() {
		b.Background(pal.rowHover)
		b.TextColor(pal.text)
	}
	b.Children(func() { ui.Icon(c, svg).Size(16, 16) })
	if b.Clicked() {
		fn()
	}
}

// buttonElement is the app's button as an element: a raised surface, or
// the accent's for the primary one.
func buttonElement(c *ui.Context, key, label, keys string, primary bool, height, radius float32, focus bool, pal *palette) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Height(height).Padding(0, 14).Gap(8).Radius(radius).AlignItems(ui.Center).Label(label)
	if focus {
		b.AutoFocus()
	}
	bg, fg := pal.control, pal.text
	if primary {
		bg, fg = pal.accentFill, ui.Hex("#ffffff")
	}
	switch {
	case b.Pressed():
		bg = bg.Mix(ui.Hex("#000000"), 0.08)
	case b.Hovered() && primary:
		bg = bg.Mix(ui.Hex("#ffffff"), 0.08)
	case b.Hovered():
		bg = pal.controlHover
	}
	face(b, pal, b.AnimateColor("bg", bg, ui.Animation{Duration: 90 * time.Millisecond})).TextColor(fg)
	b.Children(func() {
		ui.Text(c, label).FontSize(13).FontWeight(500).SingleLine()
		if keys != "" {
			ui.Text(c, keys).FontSize(12).TextColor(fg.Alpha(0.55)).SingleLine()
		}
	})
	return b
}

func sizedButtonAt(c *ui.Context, key, label, keys string, primary bool, height, radius float32, pal *palette, focus bool) bool {
	return buttonElement(c, key, label, keys, primary, height, radius, focus, pal).Clicked()
}

func sizedButton(c *ui.Context, key, label, keys string, primary bool, height, radius float32, pal *palette) bool {
	return sizedButtonAt(c, key, label, keys, primary, height, radius, pal, false)
}

// button is the app's button: a raised surface, or the accent's for the
// primary one, with a label and, optionally, its keys.
func button(c *ui.Context, key, label, keys string, primary bool, pal *palette) bool {
	return sizedButton(c, key, label, keys, primary, 30, 8, pal)
}

// defaultButton is button, focused when its dialog first appears, so that
// Return presses it.
func defaultButton(c *ui.Context, key, label, keys string, primary bool, pal *palette) bool {
	return sizedButtonAt(c, key, label, keys, primary, 30, 8, pal, true)
}

// fieldButton is a button beside a text field, of the field's height and
// corners, as a form's Add.
func fieldButton(c *ui.Context, key, label string, primary bool, pal *palette) bool {
	return sizedButton(c, key, label, "", primary, controlH+2, 7, pal)
}

type confirmation struct {
	open                       bool
	title, detail, action, alt string
	run, altRun                func()
}

// confirmDialog asks a question over the window, resolving pending once
// it is answered or dismissed.
func confirmDialog(c *ui.Context, pal *palette, pending **confirmation) bool {
	cf := *pending
	if cf == nil {
		return false
	}
	run, alt := false, false
	ui.DialogBase(c.Key("confirm"), &cf.open, func(backdrop, panel ui.Element) {
		backdrop.Background(pal.overlay)
		width := float32(380)
		if cf.alt != "" {
			width = 460
		}
		floating(panel.Width(width).Padding(22).Gap(8).Radius(14).Background(pal.popover), pal).Label(cf.title)
		ui.Text(c, cf.title).FontSize(15).FontWeight(650).TextColor(pal.text)
		if cf.detail != "" {
			ui.Text(c, cf.detail).FontSize(13).TextColor(pal.textMuted).LineHeight(1.4)
		}
		ui.Row(c).Gap(8).Justify(ui.End).Margin(14, 0, 0, 0).Children(func() {
			if button(c, "cancel", "取消", "esc", false, pal) {
				cf.open = false
			}
			if cf.alt != "" && button(c, "alt", cf.alt, "", false, pal) {
				alt = true
			}
			if defaultButton(c, "ok", cf.action, "↩", true, pal) || c.Shortcut(0, ui.KeyEnter) {
				run = true
			}
		})
	})
	if run {
		cf.open = false
		if cf.run != nil {
			cf.run()
		}
	} else if alt {
		cf.open = false
		if cf.altRun != nil {
			cf.altRun()
		}
	}
	if cf.open {
		return false
	}
	*pending = nil
	return true
}
