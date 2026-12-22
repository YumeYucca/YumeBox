// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func inspectorWidth() float32 { return min(390, max(318, fontPx(330))) }

func inspectorSpace(width float32) float32 {
	if width < inspectorWidth()+430 {
		return 0
	}
	return inspectorWidth()
}

// Keep the list mounted when a narrow window needs the entire pane for details.
func (a *workspace) withInspector(pal *palette, title string, open func() bool, closePane, main, details func()) {
	host := ui.Row().Style(s.Grow(1), s.MinHeight(0), s.MinWidth(0), s.Align(s.Stretch), s.Overflow(s.Clip))
	host.Children(func() {
		ui.Column().Style(s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(main)
		ui.Show(open, func() {
			ui.Shortcut(0, ui.KeyEscape, closePane)
			paneWidth := inspectorWidth()
			ui.Column().Key("inspector").Label(a.tr(title)).Style(
				s.NoShrink(true), s.MinHeight(0), s.Background(pal.chip),
				s.Dynamic(func() s.Attr {
					w := a.paneWidth()
					if inspectorSpace(w) == 0 {
						slide := s.TranslatePercent(100, 0)
						return s.Of(s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0), s.ZIndex(1), s.Enter(slide), s.Exit(slide))
					}
					// In a row, collapsing the reserved space already moves the pane.
					return s.Of(s.Width(paneWidth), s.Enter(s.Collapse(true)), s.Exit(s.Collapse(true)))
				}),
				ui.Animate(&ui.Transition{Pose: true, Animation: pageMotion, ExitDuration: 150 * time.Millisecond}),
			).Children(func() {
				ui.Row().Style(s.Padding(10, 10, 8, 16), s.NoShrink(true), s.Align(s.Center), s.Gap(8)).Children(func() {
					ui.Text(a.tr(title)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fontPx(15)), s.FontWeight(650), s.SingleLine(true), s.Ellipsis("…"), s.TextColor(pal.text))
					roundAction(pal, "hide-details", "x", a.tr("关闭")).OnClick(closePane)
				})
				pageScrollView("inspector-scroll", ui.NewScrollState(), func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(13), s.Padding(4, 16, 16, 16)).Children(details)
				})
			})
		})
	})
}

func (a *workspace) detail(pal *palette, label, value string) {
	if value == "" {
		return
	}
	ui.Column().Style(s.Gap(3), s.MinWidth(0)).Children(func() {
		ui.Text(a.tr(label)).Style(s.FontSize(fontPx(11.5)), s.TextColor(pal.textMuted))
		ui.Text(value).Selectable().Style(s.FontSize(fontPx(13.5)), s.TextColor(pal.text), s.LineHeight(1.35), s.BreakAll(true), s.MinWidth(0))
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
