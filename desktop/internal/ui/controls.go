// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	updownIcon = glyph("lucide-chevrons-up-down")
	checkIcon  = glyph("lucide-check")
)

const (
	controlH  = 24
	popupH    = 28
	menuPad   = 5
	menuItemH = 24
	menuTextX = 22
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
		// One signal per draft field: a draft made anew starts from its own
		// value instead of a stale one from the last window that used the key.
		return boundSignal(fmt.Sprintf("%s@%p", key, v), v)
	default:
		panic("ui: widget value is neither a signal nor a pointer")
	}
}

func boundSignal[T comparable](key string, ptr *T) *ui.Signal[T] {
	cacheKey := key + "@" + fmt.Sprintf("%p", ptr)
	v, ok := widgetSignals.Load(cacheKey)
	if !ok {
		v, _ = widgetSignals.LoadOrStore(cacheKey, ui.NewSignal(*ptr))
	}
	sig := v.(*ui.Signal[T])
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

// popup chooses *value among options, labeled by label, as a pop-up button
// no wider than width. It mirrors the choice back into *value.
func popup[T comparable](key string, value any, options []T, label func(T) string, width float32, pal *palette) ui.Element {
	sig := signalFor[T]("popup-"+key, value)
	sel := ui.SelectBase(sig)
	trig := sel.Trigger.Key(key).Label(func() string { return label(sig.Get()) }).Style(s.MaxWidth(width), s.Height(popupH), s.Padding(0, 3, 0, 10), s.Gap(6), s.Radius(popupH/2), s.Align(s.Center), s.Cursor(s.CursorDefault))
	tint := pal.text.Alpha(0.065)
	if pal.dark {
		tint = s.RGBA(255, 255, 255, 0.09)
	}
	trig.Style(
		s.Background(s.Transparent),
		s.Hover(s.Background(tint)),
		s.Pressed(s.Background(tint.Mix(pal.text, 0.06))),
	)
	trig.Children(func() {
		ui.Text(func() string { return label(sig.Get()) }).Style(s.FontSize(fontPx(13)), s.TextColor(pal.text), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1))
		disc := ui.Box().Style(s.Width(22), s.Height(22), s.Radius(11), s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true), s.Background(tint))
		disc.Children(func() { ui.Icon(updownIcon).Style(s.Width(16), s.Height(16), s.TextColor(pal.text.Alpha(0.85))) })
	})
	sel.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.MinWidth(max(width, 160)))
		ui.ScrollView().Key("items").Style(s.MaxHeight(300)).Children(func() {
			for _, o := range options {
				item := sel.Item(o)
				menuRow(item, label(o), sig.Peek() == o, false, pal)
			}
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start})
	return trig
}

// searchPopup chooses *value among the font options with mygo's
// documented ComboboxBase: clicking the field or pressing Down opens the
// options, typing filters them, arrows move the highlighted option, Enter
// or a click chooses it, and Escape or focus loss closes the list.
func (a *workspace) searchPopup(key string, value *string, options []string, label func(string) string, width float32, pal *palette) ui.Element {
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
	cb.Input.Style(
		s.Width(width), s.Height(controlH+2), s.Padding(0, 8), s.Radius(7), s.FontSize(fontPx(13)),
		s.Background(pal.control), s.BorderWidth(1), s.BorderColor(pal.cardBorder),
		s.Focused(s.BorderColor(pal.accent)),
		s.Hover(s.BorderColor(pal.cardBorder.Mix(pal.text, 0.25))),
	)
	cb.Popup(func(panel ui.Element) {
		menuPanel(panel, pal).Style(s.Width(width), s.MaxHeight(288), s.Padding(5), s.Overflow(s.Clip))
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
		ui.Show(func() bool { return len(matches()) > 0 }, func() {
			ui.ScrollView().Key("font-options").Style(
				s.Width(s.Fill),
				s.Height(func() s.Length {
					n := len(matches())
					if n > 10 {
						n = 10
					}
					return s.Px(float32(n*menuItemH + max(n-1, 0)))
				}),
			).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(1)).Children(func() {
					ui.For(matches, func(name string) string { return name }, func(name string) {
						actual := byName[name]
						cb.Item(name).Label(name).OnClick(func() { sig.Set(actual) }).Style(
							s.Height(menuItemH), s.Padding(0, 12, 0, 6), s.Radius(7), s.Align(s.Center),
							s.TextColor(pal.text),
							s.Hover(s.Background(pal.rowHover)),
							s.Checked(s.Background(pal.accentFill), s.TextColor(s.Hex("#ffffff"))),
						).Children(func() {
							ui.Text(name).Style(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
						})
					})
				})
			})
		})
		cb.Empty(func() {
			ui.Text(a.tr("无结果")).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textFaint), s.Padding(6, 12))
		})
	}, ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: 4})
	return cb.Input.Element
}

// menuPanel styles a menu: rounded, lifted off the window.
func menuPanel(panel ui.Element, pal *palette) ui.Element {
	return menu(panel.Style(s.Padding(menuPad), s.Radius(13)), pal)
}

func menuRow(item ui.Element, label string, current, highlighted bool, pal *palette) {
	item.Label(label).Style(
		s.Height(menuItemH), s.Padding(0, 12, 0, 6), s.Gap(5), s.Radius(7), s.Align(s.Center),
		s.TextColor(pal.text),
		s.Focused(s.Background(pal.accentFill), s.TextColor(s.Hex("#ffffff"))),
	)
	if highlighted {
		item.Style(s.Background(pal.accentFill), s.TextColor(s.Hex("#ffffff")))
	}
	item.Children(func() {
		mark := ui.Icon(checkIcon).Style(s.Width(12), s.Height(12), s.NoShrink(true))
		if !current {
			mark.Style(s.Opacity(0))
		}
		ui.Text(label).Style(s.FontSize(fontPx(13)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
	})
}

func field(frame ui.Element, focused bool, pal *palette) ui.Element {
	return frame.Style(
		s.Height(controlH+2), s.Gap(6), s.Radius(7), s.Align(s.Center),
		s.Background(pal.control), s.BorderWidth(1), s.BorderColor(pal.cardBorder),
		s.Focused(s.BorderColor(pal.accent)),
		s.Hover(s.BorderColor(pal.cardBorder.Mix(pal.text, 0.25))),
	)
}

func textField(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	sig := signalFor[string]("field-"+key, value)
	frame := ui.Row().Key(key).Style(s.Cursor(s.CursorText), s.Padding(0, 8))
	if width > 0 {
		frame.Style(s.Width(width))
	} else {
		frame.Style(s.Grow(1))
	}
	var in ui.Element
	frame.Children(func() {
		t := ui.TextInputBase(sig).Placeholder(placeholder).Key("in")
		t.Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Padding(0, 8), s.FontSize(fontPx(13))).Label(placeholder)
		in = t
	})
	field(frame, in.Focused(), pal)
	return in
}

func secureField(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	sig := signalFor[string]("field-"+key, value)
	frame := ui.Row().Key(key).Style(s.Cursor(s.CursorText), s.Padding(0, 8))
	if width > 0 {
		frame.Style(s.Width(width))
	} else {
		frame.Style(s.Grow(1))
	}
	var in ui.Element
	frame.Children(func() {
		t := ui.TextInputBase(sig).Password(true).Placeholder(placeholder).Key("in")
		t.Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.Padding(0, 8), s.FontSize(fontPx(13))).Label(placeholder)
		in = t
	})
	field(frame, in.Focused(), pal)
	return in
}

func fieldBox(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	return textField(key, value, placeholder, width, pal)
}

func toggle(on any, pal *palette) ui.Element {
	key := "toggle"
	if p, ok := on.(*bool); ok {
		key = "toggle-" + fmt.Sprintf("%p", p)
	} else if sig, ok := on.(*ui.Signal[bool]); ok {
		key = fmt.Sprintf("toggle-%p", sig)
	}
	sig := signalFor[bool](key, on)
	track := pal.text.Alpha(0.14)
	if pal.dark {
		track = s.RGBA(255, 255, 255, 0.2)
	}
	sw := ui.SwitchBase(sig).Style(
		s.Width(38), s.Height(22), s.Radius(11), s.Padding(2), s.NoShrink(true),
		s.Background(track),
		s.Checked(s.Background(pal.accentFill)),
	)
	sw.Children(func() {
		ui.Box().Style(
			s.Width(18), s.Height(18), s.Radius(9), s.Background(s.Hex("#ffffff")),
			s.Shadow(
				s.BoxShadow{X: 0, Y: 1, Blur: 2, Spread: 0, Color: s.RGBA(0, 0, 0, 0.22)},
				s.BoxShadow{X: 0, Y: 0, Blur: 0, Spread: 0.5, Color: s.RGBA(0, 0, 0, 0.06)},
			),
			s.X(func() float32 {
				if sig.Get() {
					return 16
				}
				return 0
			}),
		)
	})
	return sw
}

func groupTitle(pal *palette, title string) {
	ui.Row().Style(s.Padding(0, 4)).Children(func() {
		ui.Text(title).Style(s.FontSize(fontPx(12)), s.FontWeight(600), s.TextColor(pal.textMuted))
	})
}

func settingsGroup(pal *palette, title, note string, fn func()) {
	ui.Column().Style(s.Gap(8)).Children(func() {
		if title != "" {
			groupTitle(pal, title)
		}
		if fn != nil {
			groupRows = 0
			ui.Column().Style(s.Radius(12), s.Background(pal.chip), s.Padding(4, 16)).Children(fn)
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
		ui.Box().Style(s.Height(1), s.NoShrink(true), s.Background(pal.text.Alpha(0.07)))
	}
	ui.Row().Key("row-"+label).Style(s.Padding(11, 0), s.Gap(16), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
			ui.Text(label).Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text))
			if detail != "" {
				ui.Text(detail).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted), s.LineHeight(1.35))
			}
		})
		ui.Row().Style(s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(control)
	})
}

func segmented(key string, value any, ids, labels []string) {
	segmentedIn(key, value, ids, labels, false)
}

func segmentedIn(key string, value any, ids, labels []string, fill bool) {
	pal := paletteFor()
	sig := signalFor[string]("seg-"+key, value)
	track, thumb := s.RGBA(0, 0, 0, 0.06), s.Hex("#ffffff")
	if pal.dark {
		track, thumb = s.RGBA(255, 255, 255, 0.07), s.RGBA(255, 255, 255, 0.2)
	}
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
	segParts := ui.SegmentedBase(idx)
	seg := segParts.Group.Key(key).Label(key).Style(s.Height(24), s.Padding(2), s.Radius(7), s.Background(track), s.Align(s.Center))
	if fill {
		seg.Style(s.Width(s.Fill))
	}
	seg.Children(func() {
		for _, label := range labels {
			label := label
			item := segParts.Segment()
			item.Label(label)
			item.Style(s.Padding(0, 12), s.Radius(5), s.Height(s.Fill), s.Align(s.Center), s.Justify(s.Center))
			if fill {
				item.Style(s.Grow(float32(len([]rune(label)))), s.Basis(0), s.MinWidth(0), s.Padding(0, 6))
			}
			item.Style(s.Checked(s.Background(thumb)))
			item.Children(func() {
				ui.Text(label).Style(s.FontSize(fontPx(12.5)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.TextColor(pal.text))
			})
		}
	})
}

func slicesIndex(list []string, value string) int {
	for i, v := range list {
		if v == value {
			return i
		}
	}
	return -1
}

func iconButton(key string, svg *ui.SVG, label string, pal *palette, fn func()) {
	b := ui.ButtonBase().Key(key).Label(label).Tooltip(label).Style(
		s.Width(28), s.Height(26), s.Radius(6), s.Align(s.Center), s.Justify(s.Center),
		s.TextColor(pal.textMuted),
		s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)),
		s.Pressed(s.Background(pal.rowHover.Alpha(0.12))),
	)
	b.Children(func() { ui.Icon(svg).Style(s.Width(16), s.Height(16)) })
	b.OnClick(fn)
}

func buttonElement(key, label, keys string, primary bool, height, radius float32, focus bool, pal *palette) ui.Element {
	b := ui.ButtonBase().Key(key).Label(label).Style(
		s.Height(height), s.Padding(0, 14), s.Gap(8), s.Radius(radius), s.Align(s.Center),
	)
	if focus {
		b.AutoFocus()
	}
	bg, fg := pal.control, pal.text
	if primary {
		bg, fg = pal.accentFill, s.Hex("#ffffff")
	}
	face(b, pal, bg)
	b.Style(
		s.TextColor(fg),
		s.Hover(s.Background(bg.Mix(pal.text, 0.08))),
		s.Pressed(s.Background(bg.Mix(s.Hex("#000000"), 0.08))),
	)
	b.Children(func() {
		ui.Text(label).Style(s.FontSize(fontPx(13)), s.FontWeight(500), s.SingleLine(true))
		if keys != "" {
			ui.Text(keys).Style(s.FontSize(fontPx(12)), s.TextColor(fg.Alpha(0.55)), s.SingleLine(true))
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
	open := boundSignal("confirm-"+cf.title, &cf.open)
	ui.DialogBase(open, func(backdrop, panel ui.Element) {
		backdrop.Style(s.Background(pal.overlay))
		width := float32(380)
		if cf.alt != "" {
			width = 460
		}
		floating(panel.Style(s.Width(width), s.Padding(22), s.Gap(8), s.Radius(14), s.Background(pal.popover)), pal).Label(cf.title)
		ui.Text(cf.title).Style(s.FontSize(fontPx(15)), s.FontWeight(650), s.TextColor(pal.text))
		if cf.detail != "" {
			ui.Text(cf.detail).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.LineHeight(1.4))
		}
		ui.Row().Style(s.Gap(8), s.Justify(s.End), s.Margin(14, 0, 0, 0)).Children(func() {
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
