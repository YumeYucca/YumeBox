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
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func ProfileToolbar(pal *Palette, tr func(string) string, input *ui.Signal[string], layout ui.Reader[Layout], submit, button func()) {
	ImportToolbar(pal, tr, input, layout, "subscription-url", "粘贴订阅链接", "订阅链接", submit, button)
}

func ImportToolbar(pal *Palette, tr func(string) string, input *ui.Signal[string], layout ui.Reader[Layout], key, placeholder, short string, submit, button func()) {
	ui.Spacer()
	ui.Row().Style(s.Gap(ToolbarGap), s.Align(s.Center), s.NoShrink(true)).Children(func() {
		ToolbarInput(pal, key, input, func() float32 {
			d := layout.Get()
			return min(280, max(52, d.Tools-d.Tab-ToolbarGap))
		}, toolbarH, InputOptions{
			Icon: Symbols["link"], Placeholder: tr(placeholder), Short: tr(short), Minimal: "URL", Clear: tr("清空"), Submit: submit,
		})
		ui.Dynamic(button)
	})
}

func ImportButton(pal *Palette, tr func(string) string, input *ui.Signal[string], width func() float32, blocked func(bool) func() bool, submit func()) {
	FileImportButton(pal, tr, input, width, "profile-import", "打开本地配置", "导入远程配置", blocked, submit)
}

func FileImportButton(pal *Palette, tr func(string) string, input *ui.Signal[string], width func() float32, key, localHint, remoteHint string, blocked func(bool) func() bool, submit func()) {
	ui.DynamicOn(func() bool { return strings.TrimSpace(input.Get()) != "" }, func(remote bool) {
		icon, hint := "folder", localHint
		if remote {
			icon, hint = "download", remoteHint
		}
		title := tr("导入")
		ui.ButtonBase().Key(key).Label(title).Tooltip(tr(hint)).Style(
			s.Width(width), s.Height(toolbarH), s.Radius(toolbarH/2), s.Gap(5), s.Padding(0, 8), pal.toolButton(),
		).Disabled(blocked(remote)).OnClick(submit).Children(func() {
			Symbol(icon, 16)
			ui.Text(title).Style(PageTabFont(), s.MinWidth(0), s.Ellipsis("…"))
		})
	})
}

var fieldFeedback = ui.Animate(&ui.Transition{
	Animation: ui.Animation{Duration: 120 * time.Millisecond, Ease: ui.EaseOut},
	Colors:    true, Shadow: true,
})

// Focus can belong to the field itself or its editable child. Keep the
// border width fixed so focusing a field never moves its text.
func fieldFrame(frame ui.Element, pal *Palette, resting s.Attr) ui.Element {
	return frame.Style(s.BorderWidth(1), s.TextColor(pal.Text), fieldFeedback, s.Dynamic(func() s.Attr {
		if frame.FocusWithin() {
			return s.Of(s.Background(pal.Control), s.BorderColor(pal.Accent),
				s.Shadow(s.BoxShadow{Spread: 2, Color: pal.Accent.Alpha(.18)}))
		}
		return resting
	}))
}

type InputOptions struct {
	Icon                               *ui.SVG
	Placeholder, Short, Minimal, Clear string
	Popover                            *ui.Signal[bool]
	Submit                             func()
}

func ToolbarInput(pal *Palette, key string, value *ui.Signal[string], width func() float32, height float32, opts InputOptions) ui.Element {
	frame := ui.Row().Key(key).Style(s.Height(height), s.Padding(0, 8, 0, 10), s.Gap(6),
		s.Align(s.Center), s.Radius(height/2), s.Cursor(s.CursorText), s.NoShrink(true))
	if width != nil {
		frame.Style(s.Width(width))
	}
	fieldFrame(frame, pal, s.Of(s.Background(pal.Track), s.BorderColor(s.Transparent)))
	var input ui.Element
	frame.Children(func() {
		ui.Icon(opts.Icon).Style(s.Width(15), s.Height(15), s.NoShrink(true), fieldFeedback, s.TextColor(func() s.Color {
			if frame.FocusWithin() {
				return pal.Text
			}
			return pal.TrackMuted
		}))
		field := ui.TextInputBase(value).OnSubmit(opts.Submit)
		textWidth := ui.Current().ShapeText(opts.Placeholder, s.FontSize(fontPx(13)), 0).Width
		shortWidth := ui.Current().ShapeText(opts.Short, s.FontSize(fontPx(13)), 0).Width
		size := field.Size()
		field.Placeholder(func() string {
			if opts.Minimal != "" && size.Get().Width < shortWidth+4 {
				return opts.Minimal
			}
			if size.Get().Width < textWidth+4 {
				return opts.Short
			}
			return opts.Placeholder
		}).OnTextKey(func(k ui.TextKey) bool {
			if k.Key != ui.KeyEscape {
				return false
			}
			if value.Peek() != "" {
				value.Set("")
				return true
			}
			if opts.Popover != nil {
				opts.Popover.Set(false)
				return true
			}
			return false
		})
		input = field.Key("in").Label(opts.Placeholder).FocusRing(false).Style(s.Grow(1), s.MinWidth(0), s.AlignSelf(s.Stretch), s.FontSize(fontPx(13)), s.PlaceholderColor(pal.TrackMuted))
		ui.Box().Style(s.Width(18), s.Height(18), s.NoShrink(true)).Children(func() {
			ui.Show(func() bool { return value.Get() != "" }, func() {
				roundButton(pal, "clear-query", opts.Clear).Children(func() { Symbol("x", 12) }).Style(s.Width(18), s.Height(18), s.Radius(9)).OnClick(func() { value.Set(""); input.Focus() })
			})
		})
	})
	frame.OnClick(func() { input.Focus() })
	return input
}
