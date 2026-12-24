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
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const detailTextInset = pageInset + 6

func detailPaneLimit() float32 {
	return (ui.Current().Size().Get().Height-topBar)*.55 - paneGap
}

// Size each pane for its layout, never the contents of the selected row.
func (a *workspace) detailPane(pal *palette, key, title string, bodyHeight float32, closePane, content func()) {
	ui.Shortcut(0, ui.KeyEscape, closePane)
	windowPane(pal).Key(key+"-panel").Label(a.tr(title)).Style(
		s.Grow(0), s.NoShrink(true), s.Margin(0, paneGap, paneGap, paneGap),
		s.Height(detailHeaderHeight()+bodyHeight),
		s.MaxHeight(detailPaneLimit),
		s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)),
		ui.Animate(&ui.Transition{Pose: true, Animation: pageMotion}),
	).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.MaxWidth(pageMaxWidth), s.AlignSelf(s.Center), s.Grow(1), s.MinHeight(0)).Children(content)
	})
}

func detailHeaderHeight() float32 { return max(44, 24+fontPx(18)) }

func (a *workspace) detailHeader(pal *palette, title string, closePane, note, actions func()) {
	ui.Row().Style(s.Height(detailHeaderHeight()), s.NoShrink(true), s.Align(s.Center), s.Gap(8), s.Padding(8, pageInset, 6, paneGap)).Children(func() {
		ui.ButtonBase().Key("hide-details").Label(a.tr("关闭")).Tooltip(a.tr("关闭")).OnClick(closePane).Style(
			s.Grow(1), s.MinWidth(0), s.Gap(4), s.Align(s.Center), s.Justify(s.Start), s.Padding(5, detailTextInset-paneGap), s.Radius(8),
			s.TextColor(pal.textMuted), s.Hover(s.Background(pal.rowHover), s.TextColor(pal.text)), s.Pressed(s.Background(pal.rowPressed)),
		).Children(func() {
			ui.Text(a.tr(title)).Style(s.MinWidth(0), s.FontSize(fontPx(13)), s.FontWeight(500), s.SingleLine(true), s.Ellipsis("…"))
			note()
		})
		actions()
	})
}

func detailSummary(pal *palette, heading, fields, metrics func()) {
	ui.Row().Style(s.Width(s.Fill), s.Padding(4, pageInset, pageInset, pageInset), s.Gap(18), s.Wrap(true), s.Align(s.Start)).Children(func() {
		ui.Column().Style(s.Basis(fontPx(222)), s.Grow(1), s.MinWidth(0), s.PaddingLeft(detailTextInset-pageInset), s.Gap(10)).Children(func() {
			heading()
			detailFields(fields)
		})
		if metrics != nil {
			ui.Row().Style(s.Basis(fontPx(344)), s.Grow(1), s.MinWidth(0), s.Radius(listCardRadius),
				s.MinHeight(36+fontPx(60)), s.Padding(14, 16), s.Gap(14)).Material(pal.contentCard()).Children(metrics)
		}
	})
}

func detailHeadingStyle(pal *palette) s.Attr {
	return s.Of(s.MinWidth(0), s.LineHeight(1.3), s.FontSize(fontPx(18)), s.FontWeight(600), s.TextColor(pal.text))
}

func detailHeading(pal *palette, text string) {
	ui.Text(text).Selectable().Style(detailHeadingStyle(pal), s.BreakAll(true))
}

func detailFields(fields func()) {
	ui.Box().Style(s.Columns(s.Tracks(s.FitContent(), s.Fr(1))), s.Gap(7)).Children(fields)
}

func detailLabelStyle(pal *palette) s.Attr {
	return s.Of(s.FontSize(fontPx(13)), s.LineHeight(1.3), s.TextColor(pal.textMuted))
}

func detailValueStyle(pal *palette) s.Attr {
	return s.Of(s.MinWidth(0), s.FontSize(fontPx(13)), s.LineHeight(1.3),
		s.FontWeight(500), s.TextColor(pal.text), s.FontFeatures("tnum"))
}

func (a *workspace) detail(pal *palette, label, value string) {
	if value == "" {
		return
	}
	ui.Text(a.tr(label)).Style(detailLabelStyle(pal), s.MarginRight(8))
	ui.Text(value).Selectable().Style(detailValueStyle(pal), s.BreakAll(true))
}

func (a *workspace) detailMetric(pal *palette, label, value, note, hint string) {
	ui.Column().Style(s.Grow(1), s.Basis(0), s.MinWidth(0), s.Gap(4)).Children(func() {
		ui.Text(a.tr(label)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted))
		ui.Text(value).Selectable().Style(s.FontSize(fontPx(21)), s.FontWeight(600), s.FontFeatures("tnum"),
			s.TextColor(pal.text), s.MinWidth(0), s.BreakAll(true))
		if note != "" {
			text := ui.Text(note).Selectable().Style(s.FontSize(fontPx(12)), s.FontFeatures("tnum"), s.TextColor(pal.textMuted), s.MinWidth(0))
			if hint != "" {
				description := a.tr(hint) + " · " + note
				text.Label(description).Tooltip(description)
			}
		}
	})
}

func metricDivider(pal *palette) {
	ui.Box().Style(s.Width(1), s.NoShrink(true), s.Background(pal.divider))
}

// Only follow a selection that the rising pane would push out of view.
func keepSelectionVisible[T comparable, K comparable](list *ui.ListElement[T, K], rows ui.Reader[[]T], selected *Signal[T], scroll *ui.ScrollState, height float32) {
	ui.Watch(list.Size().Get, func(now, prev ui.Size) {
		if now.Height >= prev.Height {
			return
		}
		items, row, y := rows.Get(), selected.Peek(), scroll.Y()
		first := int((y + now.Height) / height)
		last := min(len(items), int((y+prev.Height)/height)+1)
		for i := first; i < last; i++ {
			if items[i] == row {
				list.ScrollTo(i, 0)
				break
			}
		}
	})
}

func displayTime(raw string) string {
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339Nano, raw)
	if err != nil {
		return raw
	}
	if t.IsZero() {
		return ""
	}
	return t.Local().Format(time.DateTime)
}

func (a *workspace) refreshInspection() {
	a.inspectionRev.Update(func(v uint64) uint64 { return v + 1 })
}

// Dispose the previous request on a controller change. No results from a
// previous session should stay visible while the next controller loads.
func inspectController[T any](a *workspace, pal *palette, read func(context.Context, *controller.Client) (T, error), view func(T)) {
	message := func(label string) {
		ui.Text(a.tr(label)).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.Padding(10, 4))
	}
	ui.Dynamic(func() {
		_ = a.inspectionRev.Get()
		client := a.client
		if client == nil {
			message("请先启动内核、预览节点或连接远程控制器")
			return
		}
		ui.Errored(func(err error, retry func()) {
			message(err.Error())
			actionBtn("inspection-retry", a.tr("重试"), pal).OnClick(retry)
		}, func() {
			result := ui.NewAsync(func() *controller.Client { return client }, read)
			ui.Loading(func() { message("正在加载") }, func() {
				ui.Dynamic(func() { view(result.Get()) })
			})
		})
	})
}
