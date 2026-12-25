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
	"fmt"
	"strings"
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	updownIcon = glyph("lucide-chevrons-up-down")
	checkIcon  = glyph("lucide-check")
)

const (
	controlH = 32
	popupH   = 28
	menuPad  = 5
)

var widgetSignals sync.Map

// requestRefresh asks the workspace to rebuild its reactive view after a
// control that changes state outside a signal changed.
var requestRefresh = func() {}

// boundSignal keeps one mygo signal per widget key and mirrors it back to
// the plain draft pointer the older views still read.
func signalFor[T comparable](key string, value any) *ui.Signal[T] {
	switch v := value.(type) {
	case *ui.Signal[T]:
		return v
	case *T:
		return boundSignal(key, v)
	default:
		panic("ui: widget value is neither a signal nor a pointer")
	}
}

func boundSignal[T comparable](key string, ptr *T) *ui.Signal[T] {
	cacheKey := fmt.Sprintf("%s@%p", key, ptr)
	v, ok := widgetSignals.Load(cacheKey)
	if !ok {
		v, _ = widgetSignals.LoadOrStore(cacheKey, ui.NewSignal(*ptr))
	}
	sig := v.(*ui.Signal[T])
	if sig.Peek() != *ptr {
		sig.Set(*ptr)
	}
	ui.OnCleanup(func() { widgetSignals.Delete(cacheKey) })
	first := true
	ui.Watch(func() T { return sig.Get() }, func(v, _ T) {
		*ptr = v
		if first {
			first = false
			return
		}
		if !strings.HasPrefix(key, "field-") {
			requestRefresh()
		}
	})
	return sig
}

// Let mygo follow the trigger and flip to the roomier side on resize or scroll.
func popupPlacement(align s.Alignment) ui.Placement {
	return ui.Placement{Side: ui.SideBottom, Align: align, Offset: 6, EdgeMargin: 8}
}

func menuItemHeight() float32 { return max(30, fontPx(24)) }

func actionMenuBase(trigger ui.Element, pal *palette) *ui.MenuParts {
	open := ui.NewSignal(false)
	trigger.Style(s.When(open, s.Background(pal.rowSelected)))
	return trigger.MenuBase(open)
}

func actionMenu(trigger ui.Element, pal *palette, align s.Alignment, width float32, items func(*ui.MenuParts)) {
	m := actionMenuBase(trigger, pal)
	m.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.Width(width), s.Gap(2))
		items(m)
	}, popupPlacement(align))
}

// popup chooses *value among options, labeled by label, as a pop-up button
// no wider than width. It mirrors the choice back into *value.
func popup[T comparable](key string, value any, options []T, label func(T) string, width float32, pal *palette) ui.Element {
	sig := signalFor[T]("popup-"+key, value)
	sel := ui.SelectBase(sig)
	trig := sel.Trigger.Key(key).Label(func() string { return label(sig.Get()) }).Style(s.MaxWidth(width), s.Height(popupH), s.Padding(0, 3, 0, 10), s.Gap(6), s.Radius(popupH/2), s.Align(s.Center), s.Cursor(s.CursorDefault))
	trig.Style(pal.toolButton(), s.TextColor(pal.text), s.When(sel.Open, s.Background(pal.rowSelected)))
	trig.Children(func() {
		ui.Text(func() string { return label(sig.Get()) }).Style(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		disc := ui.Box().Style(s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Background(pal.rowHover))
		disc.Children(func() { ui.Icon(updownIcon).Style(s.Width(16), s.Height(16)) })
	})
	sel.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.MinWidth(max(width, 160)), s.MaxHeight(300), s.Overflow(s.Scroll))
		for _, o := range options {
			menuRow(sel.Item(o), label(o), sig.Peek() == o, pal)
		}
	}, popupPlacement(s.End))
	return trig
}

// searchPopup chooses *value among the font options with mygo's
// documented ComboboxBase: clicking the field or pressing Down opens the
// options, typing filters them, arrows move the highlighted option, Enter
// or a click chooses it, and Escape or focus loss closes the list.
func (a *workspace) searchPopup(key string, value any, options []string, label func(string) string, width float32, pal *palette) ui.Element {
	sig := signalFor[string]("search-"+key, value)
	byName := make(map[string]string, len(options))
	names := make([]string, 0, len(options))
	for _, o := range options {
		name := label(o)
		if _, exists := byName[name]; !exists {
			byName[name] = o
			names = append(names, name)
		}
	}
	display := ui.NewSignal(label(sig.Peek()))
	ui.Watch(func() string { return sig.Get() }, func(v, _ string) {
		name := label(v)
		if display.Peek() != name {
			display.Set(name)
		}
	})
	cb := ui.ComboboxBase(display)
	cb.Input.Key(key).Placeholder(a.tr("搜索字体"))
	cb.Input.Label(a.tr("界面字体"))
	cb.Input.FocusRing(false).Style(s.Width(width), s.Padding(0, 8), s.FontSize(fontPx(13)))
	field(cb.Input.Element, pal)
	cb.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.Width(width), s.MaxHeight(288), s.Overflow(s.Scroll))
		matches := func() []string {
			q := strings.ToLower(strings.TrimSpace(cb.Filter()))
			var out []string
			for _, name := range names {
				actual := byName[name]
				if q == "" || strings.Contains(strings.ToLower(name), q) || strings.Contains(strings.ToLower(actual), q) {
					out = append(out, name)
				}
			}
			return out
		}
		ui.For(matches, func(name string) string { return name }, func(name string) {
			actual := byName[name]
			cb.Item(name).Label(name).OnClick(func() { sig.Set(actual) }).Style(
				s.Height(menuItemHeight()), s.NoShrink(true), s.Padding(0, 10), s.Radius(7), s.Align(s.Center),
				s.TextColor(pal.text), s.Hover(s.Background(pal.rowHover)), s.Checked(pal.selectionFill()),
			).Children(func() {
				ui.Text(name).Style(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).TooltipTruncated()
			})
		})
		cb.Empty(func() {
			ui.Text(a.tr("无结果")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textFaint), s.Padding(6, 12))
		})
	}, popupPlacement(s.Start))
	return cb.Input.Element
}

// menuPanel styles a menu: rounded, lifted off the window.
func menuPanel(panel ui.Element, pal *palette) ui.Element {
	return floating(panel.Scrollbars(false).Style(s.Padding(menuPad), s.Radius(13)), pal)
}

func menuRow(item ui.Element, label string, current bool, pal *palette) {
	item.Label(label).Style(
		s.Height(menuItemHeight()), s.NoShrink(true), s.Padding(0, 12, 0, 8), s.Gap(7), s.Radius(7), s.Align(s.Center), s.Justify(s.Start),
		s.TextColor(pal.text), s.Hover(s.Background(pal.rowHover)), s.Focused(pal.selectionFill()),
		s.Disabled(s.TextColor(pal.textFaint)),
	)
	item.Children(func() {
		mark := ui.Icon(checkIcon).Style(s.Width(12), s.Height(12), s.NoShrink(true))
		if !current {
			mark.Style(s.Opacity(0))
		}
		ui.Text(label).Style(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0)).TooltipTruncated()
	})
}

var fieldFeedback = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut},
	Colors:    true, Shadow: true,
})

// Focus can belong to the field itself or its editable child. Keep the
// border width fixed so focusing a field never moves its text.
func fieldFrame(frame ui.Element, pal *palette, resting s.Attr) ui.Element {
	return frame.Style(s.BorderWidth(1), s.TextColor(pal.text), fieldFeedback, s.Dynamic(func() s.Attr {
		if frame.FocusWithin() {
			return s.Of(s.Background(pal.control), s.BorderColor(pal.accent),
				s.Shadow(s.BoxShadow{Spread: 2, Color: pal.accent.Alpha(.18)}))
		}
		return resting
	}))
}

func field(frame ui.Element, pal *palette) {
	fieldFrame(frame, pal, s.Of(
		s.Background(pal.control), s.BorderColor(pal.cardBorder), s.Hover(s.BorderColor(pal.borderHover)),
	)).Style(s.Height(controlH), s.Gap(6), s.Radius(8), s.Align(s.Center), s.PlaceholderColor(pal.textFaint))
}

func textField(key string, value any, placeholder string, width float32, pal *palette, changed ...func()) ui.Element {
	sig := signalFor[string]("field-"+key, value)
	frame := ui.Row().Key(key).Style(s.Cursor(s.CursorText), s.Padding(0, 8))
	if width > 0 {
		frame.Style(s.Width(width))
	} else {
		frame.Style(s.Grow(1))
	}
	frame.Children(func() {
		t := ui.TextInputBase(sig).Placeholder(placeholder).Key("in")
		t.FocusRing(false).Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Padding(0, 8), s.FontSize(fontPx(13))).Label(placeholder)
		if len(changed) > 0 && changed[0] != nil {
			onTextFieldChanged(t, value, sig, changed[0])
		}
	})
	field(frame, pal)
	return frame
}

func onTextFieldChanged[T comparable](t ui.Element, value any, sig *ui.Signal[T], fn func()) {
	t.OnChange(func() {
		if ptr, ok := value.(*T); ok {
			*ptr = sig.Peek()
		}
		fn()
	})
}

func searchField(key string, value any, placeholder string, width float32) ui.Element {
	return textField(key, value, placeholder, width, paletteFor())
}

func secureField(key string, value any, placeholder string, width float32, pal *palette, changed ...func()) ui.Element {
	sig := signalFor[string]("field-"+key, value)
	frame := ui.Row().Key(key).Style(s.Cursor(s.CursorText), s.Padding(0, 8))
	if width > 0 {
		frame.Style(s.Width(width))
	} else {
		frame.Style(s.Grow(1))
	}
	frame.Children(func() {
		t := ui.TextInputBase(sig).Password(true).Placeholder(placeholder).Key("in")
		t.FocusRing(false).Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Padding(0, 8), s.FontSize(fontPx(13))).Label(placeholder)
		if len(changed) > 0 && changed[0] != nil {
			onTextFieldChanged(t, value, sig, changed[0])
		}
	})
	field(frame, pal)
	return frame
}

// The dashboard and settings can rebuild during a toggle. Keep only the
// knob's visual position across mounts, keyed by the fixed control IDs.
type switchMotion struct {
	from, target, position float32
	start                  time.Time
}

func (m *switchMotion) at(p *ui.Painter, on bool) float32 {
	var target float32
	if on {
		target = 1
	}
	if m.target != target {
		m.from, m.target, m.start = m.position, target, p.Now()
	}
	if m.position != target {
		t := float32(p.Now().Sub(m.start)) / float32(190*time.Millisecond)
		if t >= 1 || p.ReduceMotion() {
			m.position = target
		} else {
			m.position = m.from + (target-m.from)*t*t*(3-2*t)
			p.AnimationFrame()
		}
	}
	return m.position
}

func (a *workspace) switchControl(key string, on bool, label string, change func(bool)) ui.Element {
	return a.switchSignal(key, NewSignal(on), label, change)
}

func (a *workspace) switchSignal(key string, sig *Signal[bool], label string, change func(bool)) ui.Element {
	if a.switches == nil {
		a.switches = make(map[string]*switchMotion)
	}
	m := a.switches[key]
	if m == nil {
		m = &switchMotion{}
		if sig.Peek() {
			m.position, m.target = 1, 1
		}
		a.switches[key] = m
	}
	pal := ui.Untrack(paletteFor)
	rtl := ui.Untrack(func() bool { return ui.Current().Direction() == ui.RightToLeft })
	sw := ui.SwitchBase(sig).Key(key).Label(label).Style(
		s.Width(36), s.Height(21), s.NoShrink(true), s.Radius(11),
	)
	sw.Draw(func(p *ui.Painter, r ui.Rect) {
		x := m.at(p, sig.Peek())
		off, on := pal.switchOff, pal.accentFill
		switch {
		case p.Disabled():
			on = pal.accentPressed
		case p.Pressed():
			off, on = off.Mix(on, .06), pal.accentPressed
		case p.Hovered():
			off, on = off.Mix(on, .03), pal.accentHover
		}
		p.Fill(r, off.Mix(on, x), r.H/2)
		if rtl {
			x = 1 - x
		}
		d := r.H - 4
		thumb := ui.Rect{X: r.X + 2 + x*(r.W-r.H), Y: r.Y + 2, W: d, H: d}
		p.Fill(thumb, pal.onAccent, d/2)
	})
	sw.OnChange(func() {
		sw.Repaint()
		change(sig.Peek())
	})
	return sw
}

func groupTitle(pal *palette, title string) {
	ui.Row().Style(s.Gap(10), s.Padding(0, 4), s.Align(s.Center)).Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(12)), s.FontWeight(600), s.TextColor(pal.textMuted), s.SingleLine(true))
		ui.Box().Style(s.Height(1), s.Grow(1), s.Background(pal.divider))
	})
}

func settingsGroup(pal *palette, title, note string, fn func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		if title != "" {
			groupTitle(pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column().Style(s.Radius(compactCardRadius), s.Padding(4, 20)).Material(pal.contentCard()).Children(fn)
		}
		if note != "" {
			ui.Text(note).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textFaint), s.LineHeight(1.4), s.Padding(0, 4))
		}
	})
}

var groupRows int

func settingRow(pal *palette, label, detail string, control func()) {
	groupRows++
	if groupRows > 1 {
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.divider))
	}
	ui.Row().Key("row-"+label).Style(s.Padding(11, 0), s.Wrap(true), s.Gap(10), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Basis(fontPx(82)), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.LineHeight(1.35))
			}
		})
		if control != nil {
			ui.Row().Style(s.MaxWidth(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(control)
		}
	})
}

func (a *workspace) segmented(key string, value any, ids, labels []string) {
	pal := ui.Untrack(paletteFor)
	sig := signalFor[string]("seg-"+key, value)
	idx := ui.NewSignal(max(slicesIndex(ids, sig.Peek()), 0))
	ui.Watch(func() string { return sig.Get() }, func(v, _ string) {
		i := max(slicesIndex(ids, v), 0)
		if idx.Peek() != i {
			idx.Set(i)
		}
	})
	ui.Watch(func() int { return idx.Get() }, func(i, _ int) {
		if i >= 0 && i < len(ids) && sig.Peek() != ids[i] {
			sig.Set(ids[i])
		}
	})
	parts := ui.SegmentedBase(idx)
	bar := parts.Group.Key(key).Label(key).Style(s.Height(max(26, fontPx(20))), s.Padding(2), s.Radius(8), s.Background(pal.track), s.Align(s.Center))
	buttons := make([]ui.Element, len(labels))
	bar.Children(func() {
		for i, label := range labels {
			item := parts.Segment().Style(s.Padding(0, 12), s.Radius(6), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
			buttons[i] = tabContent(pal, item, label, "", tabFull)
		}
	})
	a.slidingThumb(key, pal, bar, buttons, idx.Get, 6)
}

func slicesIndex(list []string, value string) int {
	for i, v := range list {
		if v == value {
			return i
		}
	}
	return -1
}

func (pal *palette) primaryAction() s.Attr {
	return s.Of(
		s.Background(pal.accentFill), s.TextColor(pal.onAccent),
		s.Hover(s.Background(pal.accentHover), s.TextColor(pal.onAccent)),
		s.Pressed(s.Background(pal.accentPressed), s.TextColor(pal.onAccent)),
		s.Disabled(s.Background(pal.track), s.TextColor(pal.textFaint)),
	)
}

func buttonElement(key, label, keys string, primary bool, height, radius float32, focus bool, pal *palette) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(height), s.Padding(0, 14), s.Gap(8), s.Radius(radius), s.Align(s.Center),
	)
	if focus {
		b.AutoFocus()
	}
	if primary {
		b.Style(pal.primaryAction())
	} else {
		b.Style(
			s.Padding(0, 13), s.Background(pal.control), s.TextColor(pal.text),
			s.BorderWidth(1), s.BorderColor(pal.cardBorder),
			s.Hover(s.Background(pal.controlHover), s.BorderColor(pal.borderHover)),
			s.Pressed(s.Background(pal.controlPressed)),
			s.Disabled(s.Background(pal.track), s.TextColor(pal.textFaint)),
		)
	}
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(fontPx(13)), s.FontWeight(500), s.SingleLine(true))
		if keys != "" {
			ui.Text(keys).Style(s.FontSize(fontPx(12)), s.Opacity(.8), s.SingleLine(true))
		}
	})
	return b
}

type confirmation struct {
	open                       bool
	title, detail, action, alt string
	run, altRun                func()
}

func confirmDialog(pal *palette, pending **confirmation) {
	cf := *pending
	if cf == nil {
		return
	}
	open := ui.NewSignal(cf.open)
	ui.Watch(open.Get, func(shown, _ bool) {
		cf.open = shown
		if !shown && *pending == cf {
			*pending = nil
		}
	})
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(pal.overlay))
		width := float32(380)
		if cf.alt != "" {
			width = 460
		}
		backdrop.Style(s.Padding(24))
		floating(panel.Style(s.Width(width), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill), s.Padding(22), s.Gap(8), s.Radius(14)), pal).Label(cf.title)
		ui.ScrollView().Scrollbars(false).Style(s.MinHeight(0), s.Gap(8)).Children(func() {
			ui.Text(cf.title).Style(s.FontSize(fontPx(15)), s.FontWeight(650), s.TextColor(pal.text), s.BreakAll(true))
			if cf.detail != "" {
				ui.Text(cf.detail).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.LineHeight(1.4), s.BreakAll(true))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Wrap(true), s.Gap(8), s.Justify(s.End), s.Margin(14, 0, 0, 0)).Children(func() {
			cancel := buttonElement("cancel", "取消", "esc", false, 30, 8, false, pal)
			cancel.OnClick(func() {
				open.Set(false)
				*pending = nil
			})
			if cf.alt != "" {
				alt := buttonElement("alt", cf.alt, "", false, 30, 8, false, pal)
				alt.OnClick(func() {
					open.Set(false)
					*pending = nil
					if cf.altRun != nil {
						cf.altRun()
					}
				})
			}
			ok := buttonElement("ok", cf.action, "↩", true, 30, 8, true, pal)
			ok.OnClick(func() {
				open.Set(false)
				*pending = nil
				if cf.run != nil {
					cf.run()
				}
			})
		})
	})
}

func withGroupRows(fn func()) {
	previous := groupRows
	groupRows = 0
	fn()
	groupRows = previous
}
