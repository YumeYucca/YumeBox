// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package ui

import (
	"context"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	engine "github.com/YumeYucca/YumeBox/desktop/internal/features/core"
	secretsvc "github.com/YumeYucca/YumeBox/desktop/internal/features/secrets"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func OverrideEditor(pal *dashboard.Palette, tr func(string) string, doc *editor.State, note string, locked func() bool, save func(string), extra func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
		ui.Text(tr("默认覆写")).Style(s.FontSize(16), s.FontWeight(650))
		ui.Text(tr(note)).Style(s.FontSize(13), s.TextColor(pal.TextMuted))
		OverrideCode(pal, tr("覆写 YAML"), doc)
		ui.Row().Style(s.Wrap(true), s.Gap(8)).Children(func() {
			ui.PrimaryButton(tr("保存")).Disabled(locked).OnClick(func() { save(doc.Buffer.String()) })
			ui.Button(tr("清除覆写")).Disabled(locked).OnClick(func() { save("") })
		})
		if extra != nil {
			extra()
		}
	})
}

func OverrideCode(pal *dashboard.Palette, title string, doc *editor.State) {
	ui.Text(title).Style(s.FontWeight(550))
	ui.Column().Style(s.Height(240), s.Background(pal.Card), s.BorderWidth(1), s.BorderColor(pal.Divider), s.Radius(8), s.Overflow(s.Clip)).Children(func() {
		doc.Font.Size = fontPx(13)
		doc.Theme = &editor.Theme{Background: pal.Card, LineNumber: pal.TextFaint, Cursor: pal.Accent}
		editor.View(doc).Label(title).Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0))
	})
}

func (a *workspace) overridePage(pal *dashboard.Palette) {
	a.overrideLibraryPage(pal)
	doc := dashboard.Document(a.cfg.Peek().DefaultOverride, "override.yaml")
	OverrideEditor(pal, a.tr, doc, "保存后自动应用到本地配置。", a.blocked(runtimeChange), func(patch string) {
		if err := override.ValidateNativePatch(patch); err != nil {
			a.problem.Set(err.Error())
			return
		}
		a.saveDefaultOverride(patch, func() {
			if patch == "" {
				doc.Buffer.Reset("")
			}
		})
	}, nil)
}

func (a *workspace) saveDefaultOverride(patch string, done func()) {
	cfg := a.cfg.Peek()
	if cfg.DefaultOverride == patch {
		done()
		return
	}
	save := func() {
		next := a.cfg.Peek()
		next.DefaultOverride = patch
		a.cfg.Set(next)
		a.scheduleSettingsSave()
		done()
	}
	p, ok := a.library.Peek().Current()
	if !ok || a.remote.Peek() || a.local.Peek().Phase != engine.Running {
		save()
		return
	}
	cfg.DefaultOverride = patch
	key := a.keys[p.ID]
	a.run(runtimeChange, "应用覆写", func(ctx context.Context) (completion, error) {
		if p.Encrypted() && key == "" {
			var err error
			key, err = a.secrets.Get(ctx, secretsvc.AgeKey(p.ID))
			if err != nil {
				return nil, err
			}
		}
		apply, err := a.launch(ctx, p, key, cfg)
		return func() {
			apply()
			if err == nil {
				save()
			}
		}, err
	})
}
