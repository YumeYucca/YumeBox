// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"
	engine "github.com/YumeYucca/YumeBox-Desktop/internal/runtime"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func (a *workspace) shortcutPane(cfg storage.Settings, node bool) {
	target, iconName, title, color := "配置", "scroll-text", "当前配置", violet
	if node {
		target, iconName, title, color = "代理", "rocket", "当前节点", ocean
	}
	pane := frosted(ui.Column(), cfg).Style(stretch, s.Basis(0), s.Gap(12), s.Padding(16, 17), s.Cursor(s.CursorPointer), s.Hover(s.Background(sheet)))
	pane.OnClick(func() { a.navigate(target) }).Children(func() {
		glassSurface(cfg)
		paneHeader(iconName, a.tr(title), color)
		ui.Text(func() string {
			if node {
				if snap := a.data.Get(); snap != nil {
					if name := snap.Proxies[a.group.Get()].Now; name != "" {
						return name
					}
				}
				return a.tr("选择节点")
			}
			if a.remote.Get() {
				return a.tr("外部控制器")
			}
			if p, ok := a.library.Get().Current(); ok {
				return p.Name
			}
			return a.tr("尚未导入")
		}).Style(s.SingleLine(true), s.FontWeight(s.Bold), s.FontSize(18))
		ui.Spacer()
		ui.Text(func() string {
			if node {
				if snap := a.data.Get(); snap != nil {
					return a.group.Get() + "  ·  " + fmt.Sprint(len(snap.Proxies[a.group.Get()].All)) + " " + a.tr("节点")
				}
				return a.tr("停止时可预览")
			}
			if a.remote.Get() {
				return a.connected.Get()
			}
			if p, ok := a.library.Get().Current(); ok {
				if p.Total > 0 {
					return a.tr("剩余") + "  " + formatBytes(max(0, p.Total-p.Upload-p.Download))
				}
				if p.Expire > 0 {
					return time.UnixMilli(p.Expire).Format("2006.01.02") + "  " + a.tr("到期")
				}
				if p.Remote() {
					return a.tr("订阅")
				}
				return a.tr("本地文件")
			}
			return a.tr("添加订阅")
		}).Style(muted, s.SingleLine(true))
		if !node {
			ui.Show(func() bool { p, ok := a.library.Get().Current(); return ok && p.Total > 0 && !a.remote.Get() }, func() {
				ui.Box().Style(s.Height(5), s.Background(wash), s.Radius(3)).Children(func() {
					ui.Box().Style(s.Height(5), s.Background(violet), s.Radius(3), s.Dynamic(func() s.Attr {
						p, _ := a.library.Get().Current()
						return s.Width(s.Percent(100 * max(0, min(1, float32(p.Upload+p.Download)/float32(max(1, p.Total))))))
					}))
				})
			})
		}
	})
}

func (a *workspace) launchBar(cfg storage.Settings, narrow bool) {
	frosted(ui.Row(), cfg).Style(row, s.Padding(12, 14), s.Gap(12), s.NoShrink(true)).Children(func() {
		glassSurface(cfg)
		ui.Row().Style(row, s.Cursor(s.CursorPointer), s.MaxWidth(s.Percent(35))).OnClick(func() { a.settingsTab.Set("网络与运行"); a.navigate("设置") }).Children(func() {
			ui.Box().Style(s.Width(40), s.Height(40), s.Radius(14), s.Align(s.Center), s.Justify(s.Center), s.Background(accent.Alpha(.12)), s.TextColor(accent)).Children(func() { symbol("settings-2", 19) })
			ui.Show(func() bool { return !narrow || a.data.Get() == nil }, func() {
				ui.Column().Style(s.Gap(3), s.MinWidth(0)).Children(func() {
					ui.Text(func() string {
						if a.remote.Get() {
							return a.tr("外部控制器")
						}
						if st := a.local.Get(); st.Phase == engine.Running && !st.Preview {
							return a.tr(st.Mode)
						}
						return a.tr(cfg.Network)
					}).Style(s.FontWeight(s.Bold), s.SingleLine(true))
					ui.Text(func() string {
						if a.remote.Get() {
							return a.connected.Get()
						}
						return a.kernelLabel()
					}).Style(muted, s.FontSize(12), s.SingleLine(true))
				})
			})
		})
		ui.Spacer()
		ui.Show(func() bool { return !narrow && a.data.Get() != nil && !a.local.Get().Preview }, func() {
			ui.Button("").Label(a.tr("活动连接")).Tooltip(a.tr("活动连接")).Style(touch, s.Gap(7), s.Padding(0, 10), s.Height(37), s.Radius(12), s.Background(s.Transparent), s.Hover(s.Background(wash)), s.BorderWidth(0)).OnClick(func() { a.navigate("连接") }).Children(func() {
				symbol("link", 15)
				ui.Text(func() string { return fmt.Sprint(len(a.metrics.Get().Connections)) }).Style(s.FontWeight(s.Semibold))
			})
		})
		ui.DynamicOn(a.data.Get, func(snap *proxy.Snapshot) {
			if snap == nil || a.local.Peek().Preview {
				return
			}
			if a.local.Peek().AccessMode != "" {
				ui.Text(a.tr("规则")).Style(muted)
				return
			}
			ui.Row().Style(s.Gap(2), s.Radius(15), s.Padding(4), s.Background(wash)).Children(func() {
				for _, mode := range []string{"rule", "global", "direct"} {
					label := map[string]string{"rule": "规则", "global": "全局", "direct": "直连"}[mode]
					btn := action(a.tr(label), func() {
						if !strings.EqualFold(mode, snap.Mode) {
							a.mode(mode)
						}
					}).Style(s.Height(34), s.Padding(0, 12), s.Background(s.Transparent)).Disabled(a.busy)
					if strings.EqualFold(mode, snap.Mode) {
						btn.Style(s.Background(sheet), s.TextColor(accent), s.FontWeight(s.Bold), softShadow)
					}
				}
			})
		})
		ui.Show(func() bool { st := a.local.Get(); return st.Phase == engine.Running && !st.Preview }, func() { roundAction("redo-dot", a.tr("重载"), func() { a.start(false) }).Disabled(a.busy) })
		a.launchButton()
	})
}

func (a *workspace) emptyView(icon, title string) {
	ui.Column().Style(s.Padding(26, 10), s.Gap(12), s.Align(s.Center), s.Background(sheet), s.Radius(19)).Children(func() {
		ui.Box().Style(s.Width(48), s.Height(48), s.Radius(16), s.Background(accent.Alpha(.1)), s.Align(s.Center), s.Justify(s.Center), s.TextColor(accent)).Children(func() { symbol(icon, 24) })
		ui.Text(title).Style(muted)
	})
}

func (a *workspace) sectionHeading(icon, title string, color s.Color) {
	ui.Row().Style(row).Children(func() {
		ui.Box().Style(s.Width(34), s.Height(34), s.Radius(11), s.Background(color.Alpha(.12)), s.TextColor(color), s.Align(s.Center), s.Justify(s.Center)).Children(func() { symbol(icon, 18) })
		ui.Text(a.tr(title)).Style(sectionTitle)
	})
}
