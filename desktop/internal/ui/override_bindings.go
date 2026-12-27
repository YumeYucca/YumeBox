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
	chain     *Signal[[]model.OverrideBinding]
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
	bindings := a.cfg.Peek().OverrideLibrary.Bindings(p.ID)
	a.overrideDraft.Set(&overrideBindingDraft{
		profileID: p.ID,
		name:      p.Name,
		chain:     NewSignalFunc(slices.Clone(bindings), slices.Equal[[]model.OverrideBinding]),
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
			ui.Row().Style(s.NoShrink(true), s.Padding(18, 16, 10, 22), s.Align(s.Center), s.Gap(8)).Children(func() {
				workspaceTitle(pal, title).Style(s.Grow(1))
				roundAction(pal, "profile-overrides-close", "x", a.tr("关闭")).Disabled(locked).
					OnClick(func() { a.overrideDialogOpen.Set(false) })
			})
			ui.ScrollView().Key("profile-overrides-list").Style(s.MinHeight(0), s.MinWidth(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(0, 22, 12, 22), s.Gap(10)).Children(func() {
					ui.Text(draft.name).Style(s.TextColor(pal.textMuted))
					ui.Text(a.tr("已启用的覆写按列表顺序执行。")).Style(s.TextColor(pal.textMuted))
					ui.Show(func() bool { return strings.TrimSpace(a.cfg.Get().DefaultOverride) != "" }, func() {
						ui.Text(a.tr("全局默认覆写先于此列表执行。")).Style(s.TextColor(pal.textMuted))
					})
					a.overrideBindingRows(pal, draft, locked)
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
					if slices.Equal(library.Bindings(draft.profileID), draft.chain.Peek()) {
						a.overrideDialogOpen.Set(false)
						return
					}
					a.changeOverrideLibrary(library.WithBindings(draft.profileID, draft.chain.Peek()), draft.profileID, nil,
						func() { a.overrideDialogOpen.Set(false) })
				})
			})
		})
	})
}

func (a *workspace) overrideBindingRows(pal *palette, draft *overrideBindingDraft, locked func() bool) {
	ui.Dynamic(func() {
		chain := draft.chain.Get()
		choices := a.overrideChoices(a.cfg.Get().OverrideLibrary)
		attached := make(map[string]bool, len(chain))
		for i, binding := range chain {
			attached[binding.ID] = true
			name := binding.ID
			for _, choice := range choices {
				if choice.id == binding.ID {
					name = choice.name
					break
				}
			}
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(5)).Children(func() {
				toggle := ui.ButtonBase().Key("override-toggle-"+binding.ID).Role(ui.RoleCheckBox).Label(name).
					Checked(func() bool { return binding.Enabled }).Disabled(locked).Style(
					s.Grow(1), s.MinWidth(0), s.Height(34), s.Gap(6), s.Align(s.Center), s.Justify(s.Start),
				).OnClick(func() {
					rows := slices.Clone(draft.chain.Peek())
					if index := bindingIndex(rows, binding.ID); index >= 0 {
						rows[index].Enabled = !rows[index].Enabled
						draft.chain.Set(rows)
					}
				})
				toggle.Children(func() {
					icon := "square"
					if binding.Enabled {
						icon = "check"
					}
					symbol(icon, 14)
					ui.Text(name).Style(s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				})
				move := func(offset int) {
					rows := slices.Clone(draft.chain.Peek())
					index := bindingIndex(rows, binding.ID)
					target := index + offset
					if index >= 0 && target >= 0 && target < len(rows) {
						rows[index], rows[target] = rows[target], rows[index]
						draft.chain.Set(rows)
					}
				}
				roundAction(pal, "override-up-"+binding.ID, "chevron-up", a.tr("上移")).Disabled(
					func() bool { return i == 0 || locked() }).OnClick(func() { move(-1) })
				roundAction(pal, "override-down-"+binding.ID, "chevron-down", a.tr("下移")).Disabled(
					func() bool { return i == len(chain)-1 || locked() }).OnClick(func() { move(1) })
				roundAction(pal, "override-remove-"+binding.ID, "x", a.tr("移除")).Disabled(locked).OnClick(func() {
					rows := slices.Clone(draft.chain.Peek())
					draft.chain.Set(slices.DeleteFunc(rows, func(row model.OverrideBinding) bool { return row.ID == binding.ID }))
				})
			})
		}
		for _, choice := range choices {
			if attached[choice.id] {
				continue
			}
			ui.Row().Style(s.MinWidth(0), s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(choice.name).Style(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…")).TooltipTruncated()
				ui.Button(a.tr("添加")).Key("override-add-" + choice.id).Disabled(locked).OnClick(func() {
					// Android attaches entries disabled until explicitly checked.
					rows := draft.chain.Peek()
					if bindingIndex(rows, choice.id) < 0 {
						draft.chain.Set(append(slices.Clone(rows), model.OverrideBinding{ID: choice.id}))
					}
				})
			})
		}
	})
}

func bindingIndex(rows []model.OverrideBinding, id string) int {
	return slices.IndexFunc(rows, func(row model.OverrideBinding) bool { return row.ID == id })
}
