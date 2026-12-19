// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"strconv"

	"github.com/YumeYucca/YumeBox-Desktop/internal/substore"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) substoreCard() {
	cfg := a.subConfig
	front := ui.NewSignal(strconv.Itoa(cfg.Front))
	back := ui.NewSignal(strconv.Itoa(cfg.Back))
	choices := []string{"常驻", "5 分钟", "10 分钟"}
	ttl := ui.NewSignal(choices[cfg.Minutes/5])
	ui.Column().Style(card).Children(func() {
		ui.Text("Sub-Store").Style(sectionTitle)
		ui.Text("本机回环 · Node.js · 前端 " + substore.Frontend + " · 后端 " + substore.Backend).Style(muted)
		ui.DynamicOn(a.subRunning.Get, func(running bool) {
			if running {
				ui.Row().Style(row).Children(func() {
					ui.Text(a.tr("运行中")).Style(stretch)
					primary(a.tr("打开 Sub-Store"), func() { a.openPanel("Sub-Store", a.subConfig.URL()) })
					action(a.tr("浏览器"), func() { a.externalPage(a.subConfig.URL()) })
					action(a.tr("停止服务"), func() {
						a.run("停止 Sub-Store", func(context.Context) (completion, error) {
							a.sub.Stop()
							return func() { a.subRunning.Set(false) }, nil
						})
					}).Disabled(a.busy)
				})
				return
			}
			ui.Row().Style(row).Children(func() {
				ui.Text(a.tr("前端"))
				ui.TextInput(front).Style(s.Width(80))
				ui.Text(a.tr("后端"))
				ui.TextInput(back).Style(s.Width(80))
				ui.Select(ttl, choices).Style(stretch)
			})
			ui.Row().Style(row).Children(func() {
				action(a.tr("下载并校验资源"), func() {
					a.run("下载 Sub-Store", func(ctx context.Context) (completion, error) {
						if err := a.sub.Install(ctx); err != nil {
							return nil, err
						}
						return func() { a.notice.Set("Sub-Store 前后端已就绪") }, nil
					})
				}).Disabled(a.busy)
				primary(a.tr("启动服务"), func() {
					next := substore.Config{}
					next.Front, _ = strconv.Atoi(front.Peek())
					next.Back, _ = strconv.Atoi(back.Peek())
					for i, v := range choices {
						if v == ttl.Peek() {
							next.Minutes = i * 5
						}
					}
					a.run("启动 Sub-Store", func(ctx context.Context) (completion, error) {
						if err := a.sub.Start(ctx, next); err != nil {
							return nil, err
						}
						if err := a.db.Save("substore", next); err != nil {
							a.sub.Stop()
							return nil, err
						}
						return func() { a.subConfig = next; a.subRunning.Set(true) }, nil
					})
				}).Disabled(a.busy)
			})
		})
	})
}
