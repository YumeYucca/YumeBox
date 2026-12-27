// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package pages

import (
	"context"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/override"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var panelPref = func(platform, key string) string { return "" }
var savePanelPref = func(platform, key, value string) bool { return false }

func webOverridePage(pal *dashboard.Palette, tr func(string) string, current func() *session, busy func() bool) func() {
	patch := dashboard.Document(panelPref("Web", "defaultOverride"), "override.yaml")
	source := dashboard.Document("", "config.yaml")
	problem := ui.NewSignal("")
	progress := ui.NewSignal("")
	return func() {
		desktop.OverrideEditor(pal, tr, patch, "默认覆写保存在此浏览器。提供原始配置后可应用到当前控制器。", busy, func(content string) {
			if err := override.Validate(content); err != nil {
				progress.Set("")
				problem.Set(err.Error())
				return
			}
			if !savePanelPref("Web", "defaultOverride", content) {
				progress.Set("")
				problem.Set("无法保存浏览器设置。")
				return
			}
			problem.Set("")
			if content == "" {
				patch.Buffer.Reset("")
			}
			progress.Set("已保存")
		}, func() {
			desktop.OverrideCode(pal, tr("原始配置 YAML"), source)
			ui.Row().Style(s.Gap(8), s.Wrap(true), s.Align(s.Center)).Children(func() {
				ui.PrimaryButton(tr("应用覆写")).Disabled(func() bool { return current() == nil || busy() }).OnClick(func() {
					a := current()
					if a == nil {
						return
					}
					progress.Set("")
					problem.Set("")
					original := source.Buffer.String()
					if strings.TrimSpace(original) == "" {
						problem.Set("请先提供原始配置 YAML。")
						return
					}
					raw, err := override.Apply([]byte(original), patch.Buffer.String())
					if err != nil {
						problem.Set(err.Error())
						return
					}
					a.write(func(ctx context.Context) error {
						return a.client.UpdateConfig(ctx, raw)
					}, func(err error) {
						if err != nil {
							a.err.Set(err)
							return
						}
						progress.Set("覆写已应用")
						a.refresh(nil)
					})
				})
				ui.Text(func() string { return tr(progress.Get()) }).Style(muted)
			})
			ui.Show(func() bool { return problem.Get() != "" }, func() {
				ui.Text(func() string { return tr(problem.Get()) }).Style(s.TextColor(pal.Danger))
			})
		})
	}
}
