// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type overrideBindingDraft struct {
	profileID string
	name      string
	rows      *Signal[[]overrideBindingRow]
}

type overrideBindingRow struct {
	overrideChoice
	enabled  *Signal[bool]
	attached bool
}

func (d *overrideBindingDraft) bindings() []model.OverrideBinding {
	var chain []model.OverrideBinding
	for _, row := range d.rows.Peek() {
		if row.attached || row.enabled.Peek() {
			chain = append(chain, model.OverrideBinding{ID: row.id, Enabled: row.enabled.Peek()})
		}
	}
	return chain
}

type overrideChoice struct {
	id, name, ext string
	builtin       bool
}

func (a *workspace) overrideChoices(library *model.OverrideLibrary) []overrideChoice {
	var entries []overrideChoice
	for _, item := range override.BuiltIns() {
		entries = append(entries, overrideChoice{item.ID, a.tr(item.Name), item.Ext, true})
	}
	if library != nil {
		for _, item := range library.Files {
			entries = append(entries, overrideChoice{item.ID, item.Name, item.Ext, false})
		}
	}
	return entries
}

func (a *workspace) openOverrideBindings(p model.Profile) {
	library := a.cfg.Peek().OverrideLibrary
	choices := a.overrideChoices(library)
	available := make(map[string]overrideChoice, len(choices))
	for _, choice := range choices {
		available[choice.id] = choice
	}
	rows := make([]overrideBindingRow, 0, len(choices))
	for _, binding := range library.Bindings(p.ID) {
		choice, ok := available[binding.ID]
		if !ok {
			continue
		}
		rows = append(rows, overrideBindingRow{choice, NewSignal(binding.Enabled), true})
		delete(available, binding.ID)
	}
	for _, choice := range choices {
		if _, ok := available[choice.id]; ok {
			rows = append(rows, overrideBindingRow{choice, NewSignal(false), false})
		}
	}
	a.overrideDraft.Set(&overrideBindingDraft{
		profileID: p.ID, name: p.Name, rows: NewSignalFunc(rows, slices.Equal),
	})
	a.overrideDialogOpen.Set(true)
}

func (a *workspace) overrideBindingDialog(pal *palette) {
	if a.overrideDialogOpen == nil {
		return
	}
	locked := a.blocked(runtimeChange)
	ui.Watch(a.overrideDialogOpen.Get, func(open, wasOpen bool) {
		if open || !wasOpen {
			return
		}
		if a.activeJob(runtimeChange) != nil {
			a.overrideDialogOpen.Set(true)
			return
		}
		a.overrideDraft.Set(nil)
	})
	ui.DialogBase(a.overrideDialogOpen, func(backdrop, panel ui.Element) {
		title := a.tr("配置覆写")
		backdrop.Style(s.Padding(24), s.Background(pal.overlay))
		floating(panel.Key("profile-overrides-dialog").Label(title).Style(
			s.Width(max(540, fontPx(420))), s.MaxWidth(s.Fill), s.MaxHeight(s.Fill),
			s.Radius(18), s.Overflow(s.Clip),
		), pal)
		ui.DynamicOn(a.overrideDraft.Get, func(draft *overrideBindingDraft) {
			if draft == nil {
				return
			}
			ui.Row().Style(s.NoShrink(true), s.Padding(18, 16, 14, 22), s.Align(s.Center), s.Gap(12)).Children(func() {
				ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(4)).Children(func() {
					workspaceTitle(pal, title)
					ui.Text(draft.name).Style(s.FontSize(fontPx(13)), s.TextColor(pal.textMuted), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
				roundAction(pal, "profile-overrides-close", "x", a.tr("关闭")).Disabled(locked).
					OnClick(func() { a.overrideDialogOpen.Set(false) })
			})
			a.overrideBindingRows(pal, draft, locked)
			ui.Column().Style(s.NoShrink(true), s.Padding(10, 22, 6, 22), s.Gap(3), s.TextColor(pal.textMuted), s.FontSize(fontPx(12))).Children(func() {
				ui.Text(a.tr("拖动调整顺序，仅执行已启用的覆写。"))
				ui.Show(func() bool { return strings.TrimSpace(a.cfg.Get().DefaultOverride) != "" }, func() {
					ui.Text(a.tr("全局默认覆写先于此列表执行。"))
				})
			})
			ui.Dynamic(func() {
				if message, danger, label, dismiss := a.feedbackMessage(runtimeChange); message != "" {
					ui.Row().Style(s.NoShrink(true), s.Padding(0, 22, 8, 22)).Children(func() {
						a.feedback(pal, message, danger, label, dismiss)
					})
				}
			})
			ui.Row().Style(s.NoShrink(true), s.Padding(8, 22, 20, 22), s.Gap(8), s.Justify(s.End)).Children(func() {
				ui.Button(a.tr("取消")).Disabled(locked).OnClick(func() { a.overrideDialogOpen.Set(false) })
				primaryBtn("profile-overrides-save", a.tr("保存"), pal).Disabled(locked).OnClick(func() {
					library := a.cfg.Peek().OverrideLibrary
					chain := draft.bindings()
					if slices.Equal(library.Bindings(draft.profileID), chain) {
						a.overrideDialogOpen.Set(false)
						return
					}
					a.changeOverrideLibrary(library.WithBindings(draft.profileID, chain), draft.profileID, nil,
						func() { a.overrideDialogOpen.Set(false) })
				})
			})
		})
	})
}

func (a *workspace) overrideBindingRows(pal *palette, draft *overrideBindingDraft, locked func() bool) {
	height := max(62, fontPx(40)+22)
	list := ui.List(draft.rows, func(row overrideBindingRow) string { return row.id }, func(row overrideBindingRow, state ui.ListRow) {
		state.Element().OnClick(func() {
			if !locked() {
				row.enabled.Set(!row.enabled.Peek())
			}
		})
		ui.Row().Style(s.Height(height-4), s.Width(s.Fill), s.Align(s.Center), s.Gap(12),
			s.Padding(0, 14), s.Radius(12), s.Background(pal.card),
			s.When(row.enabled, s.Background(pal.rowSelected)), s.Hover(s.Background(pal.rowHover)),
		).Children(func() {
			ui.Box().Style(s.Width(14), s.Height(20), s.NoShrink(true), s.Cursor(s.CursorGrab)).Draw(func(p *ui.Painter, r ui.Rect) {
				for i := range 6 {
					x, y := r.X+3+float32(i%2)*6, r.Y+3+float32(i/2)*6
					p.Fill(ui.Rect{X: x, Y: y, W: 3, H: 3}, pal.textFaint, 1.5)
				}
			})
			ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
				ui.Text(row.name).Style(s.FontSize(fontPx(14)), s.FontWeight(600), s.TextColor(pal.text),
					s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				ui.Text(a.overrideCaption(row.overrideChoice)).Style(s.FontSize(fontPx(12)), s.TextColor(pal.textMuted),
					s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
			})
			SettingSwitch("override-toggle-"+row.id, row.name, row.enabled.Get, row.enabled.Set).Disabled(locked)
		})
	})
	list.RowHeight(height).MoveAnimation(navMotion).Reorder(func(rows []int, to int) {
		if !locked() {
			draft.rows.Set(ui.MoveItems(draft.rows.Peek(), rows, to))
		}
	})
	list.Element.Key("profile-overrides-list").Style(s.MinHeight(0), s.Margin(0, 16), s.MaxHeight(height*7)).Disabled(locked)
}
