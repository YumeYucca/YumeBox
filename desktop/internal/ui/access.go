// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/override"

	"github.com/egoist/mygo/ui"
)

func (a *workspace) accessEditor(mode, list *ui.Signal[string]) {
	ui.Text(a.tr("应用分流 · TUN 规则模式")).Style(sectionTitle)
	ui.SelectNamed(mode, []string{override.AccessAll, override.AccessOnly, override.AccessExcept}, a.tr)
	ui.Show(func() bool { return mode.Get() != override.AccessAll }, func() {
		ui.Text(a.tr("仅选中应用会让其他和未识别的进程直连。排除名单让匹配的进程直连。其余流量按原有规则处理。")).Style(muted)
		ui.TextArea(list).Lines(3, 7).Placeholder(a.tr("每行一个进程名或可执行文件绝对路径"))
		ui.Row().Style(row).Children(func() {
			action(a.tr("选择可执行文件"), func() {
				a.pick("选择应用程序", func(path string) { list.Set(strings.TrimSpace(list.Peek() + "\n" + path)) })
			}).Disabled(a.busy)
			action(a.tr("清空名单"), func() { list.Set("") })
		})
	})
}
