// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"sync"

	"github.com/egoist/mygo/ui"
	"github.com/lobehub/lobe-mygo/pkg/action"
	"github.com/lobehub/lobe-mygo/pkg/display"
	"github.com/lobehub/lobe-mygo/pkg/feedback"
	lobefield "github.com/lobehub/lobe-mygo/pkg/field"
	"github.com/lobehub/lobe-mygo/pkg/layout"
	"github.com/lobehub/lobe-mygo/pkg/theme"
)

type popupSelection struct {
	text, last string
}

var popupSelections sync.Map

func signalFor[T comparable](key string, value any) *Signal[T] {
	switch v := value.(type) {
	case *Signal[T]:
		return v
	case *T:
		return &Signal[T]{ptr: v}
	default:
		panic("ui: widget value is neither a signal nor a pointer")
	}
}

// popup chooses *value among options with Lobe MyGo's Select, mirroring the
// choice back into the caller's value or Signal.
func popup[T comparable](key string, value any, options []T, label func(T) string, width float32, pal *palette) ui.Element {
	sig := signalFor[T]("popup-"+key, value)
	current := sig.Get()
	opts := make([]lobefield.SelectOption, len(options))
	for i, o := range options {
		opts[i] = lobefield.SelectOption{Value: fmt.Sprint(o), Label: label(o)}
	}
	props := lobefield.SelectProps{Options: opts, Size: theme.Middle, Variant: lobefield.InputOutlined}
	if selected, ok := any(sig.Ptr()).(*string); ok {
		tr := lobefield.Select(appCtx.Key(key), selected, props)
		tr.MaxWidth(width)
		return tr
	}
	// Non-string options use a persistent string selection and mirror the
	// choice back into the caller's value.
	v, _ := popupSelections.LoadOrStore(key, &popupSelection{text: fmt.Sprint(current), last: fmt.Sprint(current)})
	st := v.(*popupSelection)
	mirror := func(text string) bool {
		for _, o := range options {
			if fmt.Sprint(o) == text {
				sig.Set(o)
				return true
			}
		}
		return false
	}
	cur := fmt.Sprint(current)
	if st.text != st.last {
		if mirror(st.text) {
			cur = st.text
		} else {
			st.text = cur
		}
	} else if st.last != cur {
		st.text = cur
	}
	st.last = cur
	tr := lobefield.Select(appCtx.Key(key), &st.text, props)
	tr.MaxWidth(width)
	if st.text != cur {
		if mirror(st.text) {
			st.last = st.text
		}
	}
	return tr
}

func textField(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	return inputField(key, value, placeholder, width, false, pal)
}

func secureField(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	return inputField(key, value, placeholder, width, true, pal)
}

func inputField(key string, value any, placeholder string, width float32, password bool, pal *palette) ui.Element {
	sig := signalFor[string]("field-"+key, value)
	appCtx.Key(key)
	wrap := ui.Column(appCtx).MinWidth(0).AlignItems(ui.Stretch)
	if width > 0 {
		wrap.Width(width)
	} else {
		wrap.Grow(1)
	}
	wrap.Children(func() {
		var in ui.Element
		if password {
			in = lobefield.InputPassword(appCtx, sig.Ptr(), lobefield.InputProps{Placeholder: placeholder, Size: theme.Middle})
		} else {
			in = lobefield.Input(appCtx, sig.Ptr(), lobefield.InputProps{Placeholder: placeholder, Size: theme.Middle})
		}
		in.Label(placeholder)
	})
	return wrap
}

func fieldBox(key string, value any, placeholder string, width float32, pal *palette) ui.Element {
	return textField(key, value, placeholder, width, pal)
}

func searchField(key string, value any, placeholder string, width float32) ui.Element {
	sig := signalFor[string]("search-"+key, value)
	wrap := ui.Column(appCtx).MinWidth(0).Width(width).AlignItems(ui.Stretch)
	appCtx.Key(key)
	wrap.Children(func() {
		in := lobefield.SearchBar(appCtx, sig.Ptr(), lobefield.SearchBarProps{
			Placeholder: placeholder, Size: theme.Middle, Variant: lobefield.InputOutlined,
		})
		in.Label(placeholder)
	})
	return wrap
}

func groupTitle(pal *palette, title string) {
	display.Text(appCtx, title, display.TextProps{Type: display.TextSecondary, Strong: true, FontSize: fontPx(12)}).
		Padding(0, 4)
}

func settingsGroup(pal *palette, title, note string, fn func()) {
	ui.Column(appCtx).Gap(8).Children(func() {
		if title != "" {
			groupTitle(pal, title)
		}
		if fn != nil {
			groupCard(pal).Padding(4, 16).Children(func() { withGroupRows(fn) })
		}
		if note != "" {
			display.Text(appCtx, note, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12)}).Padding(0, 4)
		}
	})
}

func groupCard(pal *palette) ui.Element {
	return layout.Block(appCtx, layout.BlockProps{Variant: layout.BlockFilled}).Radius(workspaceCardRadius).MinWidth(0)
}

var groupRows int

func withGroupRows(fn func()) {
	previous := groupRows
	groupRows = 0
	fn()
	groupRows = previous
}

func settingRow(pal *palette, label, detail string, control func()) {
	groupedRow(pal, "row-"+label, func() {
		ui.Text(appCtx, label).FontSize(fontPx(14)).TextColor(pal.text)
		if detail != "" {
			display.Text(appCtx, detail, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(12)})
		}
	}, control)
}

func groupedRow(pal *palette, key string, text, control func()) {
	groupRows++
	if groupRows > 1 {
		layout.Divider(appCtx, layout.DividerProps{})
	}
	ui.Row(appCtx).Key(key).Padding(12, 0).Gap(16).AlignItems(ui.Center).Children(func() {
		ui.Column(appCtx).Grow(1).MinWidth(0).Gap(3).Children(text)
		if control != nil {
			ui.Row(appCtx).Shrink(0).Gap(8).AlignItems(ui.Center).Children(control)
		}
	})
}

type segmentedState struct {
	selected, last int
}

var segmentedStates sync.Map

func slicesIndex(ids []string, value string) int {
	for i, id := range ids {
		if id == value {
			return i
		}
	}
	return -1
}

func segmented(key string, value any, ids, labels []string) {
	segmentedIn(key, value, ids, labels, false)
}

// segmentedIn binds Lobe's Segmented to a persistent index, mirroring the
// chosen value back into the caller's string or Signal.
func segmentedIn(key string, value any, ids, labels []string, fill bool) {
	sig := signalFor[string]("seg-"+key, value)
	idx := max(slicesIndex(ids, sig.Get()), 0)
	stored, _ := segmentedStates.LoadOrStore("seg-"+key, &segmentedState{selected: idx, last: idx})
	st := stored.(*segmentedState)

	// A click updates the persistent index; publish it before rebuilding.
	if st.selected != st.last {
		if st.selected >= 0 && st.selected < len(ids) {
			sig.Set(ids[st.selected])
		}
		st.last = st.selected
	}
	// An external change (controller mode, restored draft) wins over a stale index.
	idx = max(slicesIndex(ids, sig.Get()), 0)
	if st.selected != idx {
		st.selected, st.last = idx, idx
	}

	appCtx.Key(key)
	props := action.SegmentedProps{Size: theme.Middle}
	if fill {
		props.Block = true
	}
	action.Segmented(appCtx, &st.selected, labels, props)

	if st.selected != st.last {
		st.last = st.selected
		if st.selected >= 0 && st.selected < len(ids) {
			sig.Set(ids[st.selected])
		}
	}
}

// switchControl draws the app's switch: a pill track with a sliding thumb,
// sized like Lobe's switch but without the shared animation state that made
// several switches drawn in one frame overlap.
func switchControl(key string, value *bool, label string, size theme.Size) ui.Element {
	appCtx.Key(key)
	pal := paletteFor()
	width, height, thumb, shift := float32(38), float32(22), float32(18), float32(16)
	if size == theme.Small {
		width, height, thumb, shift = 28, 16, 12, 12
	}
	trackColor := pal.text.Alpha(0.14)
	if pal.dark {
		trackColor = ui.RGBA(255, 255, 255, 0.2)
	}
	on := *value
	if on {
		trackColor = pal.accentFill
	}
	track := ui.SwitchBase(appCtx, value).Width(width).Height(height).Radius(height / 2).
		Padding(2).Shrink(0).Cursor(ui.CursorPointer).Background(trackColor).Label(label)
	x := float32(0)
	if on {
		x = shift
	}
	track.Children(func() {
		ui.Box(appCtx).Width(thumb).Height(thumb).Radius(thumb/2).Shrink(0).
			Background(ui.RGBA(255, 255, 255, 1)).Translate(x, 0).
			Shadow(0, 1, 2, 0, ui.RGBA(0, 0, 0, 0.22)).
			Shadow(0, 0, 0, 0.5, ui.RGBA(0, 0, 0, 0.06))
	})
	return track
}

// toggleSwitch is the middle-sized switch used by settings rows.
func toggleSwitch(key string, value *bool, label string) ui.Element {
	return switchControl(key, value, label, theme.Middle)
}

// switchOption pairs a Lobe Switch and its label as one keyed row.
func switchOption(pal *palette, key, label string, value *bool) ui.Element {
	appCtx.Key(key)
	return ui.Row(appCtx).Gap(6).AlignItems(ui.Center).Children(func() {
		toggleSwitch(key+"-switch", value, label)
		display.Text(appCtx, label, display.TextProps{
			Type: display.TextSecondary, FontSize: fontPx(12.5),
		})
	})
}

func iconButton(key string, svg *ui.SVG, label string, pal *palette, fn func()) ui.Element {
	appCtx.Key(key)
	b := action.ActionIcon(appCtx, svg, action.ActionIconProps{
		Size: theme.Middle, BlockSize: 30, GlyphSize: 16, Title: label,
	}).Label(label)
	if b.Clicked() && fn != nil {
		fn()
	}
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
	width := float32(380)
	if cf.alt != "" {
		width = 460
	}
	ok := feedback.Modal(appCtx, &cf.open, feedback.ModalProps{
		Title: cf.title, Width: width, OkText: cf.action, CancelText: "取消",
	}, func() {
		if cf.detail != "" {
			display.Text(appCtx, cf.detail, display.TextProps{Type: display.TextSecondary, FontSize: fontPx(13)})
		}
	})
	if !cf.open {
		*pending = nil
		return
	}
	if ok {
		cf.open = false
		*pending = nil
		if cf.run != nil {
			cf.run()
		}
		appCtx.Invalidate()
	}
}
