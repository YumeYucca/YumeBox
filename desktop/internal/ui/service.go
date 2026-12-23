// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/features/kernels"
	"github.com/YumeYucca/YumeBox/internal/model"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

const serviceProbeInterval = 5 * time.Second

func (a *workspace) probeService() {
	if a.serviceProbing.Peek() || a.activeJob(serviceTask) != nil || a.background.Err() != nil {
		return
	}
	a.serviceProbing.Set(true)
	checked := a.serviceChecked
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		status := a.kernels.Status()
		a.update(func() {
			a.serviceProbing.Set(false)
			if a.serviceChecked != checked || a.activeJob(serviceTask) != nil {
				return
			}
			a.serviceChecked = time.Now()
			a.serviceStatus.Set(status)
		})
	}()
}

func (a *workspace) refreshServiceIfStale() {
	if time.Since(a.serviceChecked) >= serviceProbeInterval {
		a.probeService()
	}
}

func (a *workspace) serviceStatusText(status model.ServiceStatus) string {
	switch {
	case !status.Supported:
		return "当前平台不支持内核服务"
	case status.NeedsRepair:
		return "内核服务需要修复"
	case status.Ready():
		return "运行中"
	case status.Installed:
		return "已停止"
	default:
		return "内核服务未安装"
	}
}

func serviceScope(action kernels.ServiceAction, local model.State) taskScope {
	scope := runtimeTask | serviceTask
	if action != kernels.Uninstall && kernels.Managed(local) {
		scope |= libraryTask // relaunch reads the selected profile
	}
	return scope
}

func (a *workspace) serviceBlocked(action kernels.ServiceAction) func() bool {
	return func() bool { return a.running(serviceScope(action, a.local.Get())) }
}

func (a *workspace) runServiceAction(title, toast string, action kernels.ServiceAction) {
	local := a.local.Peek()
	a.run(serviceScope(action, local), title, func(ctx context.Context) (completion, error) {
		result, err := a.kernels.ChangeService(ctx, action, local)
		return func() {
			a.serviceStatus.Set(result.Status)
			a.serviceChecked = time.Now()
			if result.Stopped != nil {
				a.bind(nil, nil, *result.Stopped, false)
			}
			if result.Uninstalled {
				mode := a.cfg.Peek().Network
				if model.UsesTun(mode) {
					a.restartAt = time.Time{}
					a.setNetworkMode(model.WithoutTun(mode))
				}
				if a.resume != nil && model.UsesTun(a.resume.network) {
					a.resume = nil
				}
			} else if result.Stopped != nil && err == nil && !a.stopPending && ctx.Err() == nil {
				a.launchCurrent()
			}
			if err == nil {
				a.settings.toast.Set(a.tr(toast))
			}
		}, err
	})
}

func (a *workspace) uninstallService() {
	a.runServiceAction(a.tr("正在卸载内核服务"), "内核服务已卸载", kernels.Uninstall)
}

func (a *workspace) confirmServiceUninstall() {
	a.settings.confirm = &confirmation{
		open: true, title: a.tr("卸载内核服务？"), detail: a.tr("卸载会停止服务托管的内核，并关闭 TUN。"),
		action: a.tr("卸载"),
		run:    a.uninstallService,
	}
	a.invalidate()
}

func (a *workspace) settingsServicePage(pal *palette) {
	a.refreshServiceIfStale()
	status := a.serviceStatus.Get()
	current := a.cfg.Get().Kernel
	settingsGroup(pal, a.tr("内核"), "", func() {
		for _, branch := range model.KernelBranches() {
			branch := branch
			label := a.kernels.Label(branch)
			if branch == current {
				settingRow(pal, label, "", func() {
					ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
						ui.Icon(symbols["check"]).Style(s.FontSize(fontPx(15)), s.TextColor(pal.accent))
						ui.Text(a.tr("当前")).Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
					})
				})
				continue
			}
			settingRow(pal, label, "", func() {
				b := actionBtn("kernel-"+branch, a.tr("切换"), pal).Disabled(func() bool { return a.running(runtimeChange) || a.remote.Get() })
				b.OnClick(func() { a.confirmSwitchKernel(branch) })
			})
		}
	})
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(a.tr("切换内核时会校验当前配置，运行中会自动重启内核。远程控制器连接时无法切换本地内核。")).
			Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
	})
	settingsGroup(pal, a.tr("内核服务"), "", func() {
		if job := findJob(a.jobs.Get(), serviceTask); job != nil {
			message := job.progress.Get()
			if message == "" {
				message = job.title
			}
			settingRow(pal, a.tr(message), "", nil)
			return
		}
		if a.serviceChecked.IsZero() && a.serviceProbing.Get() {
			settingRow(pal, a.tr("正在验证内核服务"), "", nil)
			return
		}
		detail := status.Detail
		if detail == a.serviceStatusText(status) {
			detail = ""
		}
		if detail != "" {
			detail = a.tr(detail)
		}
		settingRow(pal, a.tr(a.serviceStatusText(status)), detail, func() {
			if !status.Supported {
				return
			}
			if status.Installed {
				var button ui.Element
				title, toast, action := "正在重启内核服务", "内核服务已重启", kernels.Restart
				switch {
				case status.NeedsRepair:
					button = primaryBtn("service-repair", a.tr("修复内核服务"), pal)
					title, toast, action = "正在请求管理员权限以修复内核服务", "内核服务已修复", kernels.Install
				case status.Ready():
					button = actionBtn("service-restart", a.tr("重启内核服务"), pal)
				default:
					button = primaryBtn("service-start", a.tr("启动内核服务"), pal)
					title, toast = "正在启动内核服务", "运行中"
				}
				button.Disabled(a.serviceBlocked(action)).OnClick(func() {
					a.runServiceAction(a.tr(title), toast, action)
				})
				remove := actionBtn("service-uninstall", a.tr("卸载内核服务"), pal).Disabled(a.serviceBlocked(kernels.Uninstall))
				remove.OnClick(func() { a.confirmServiceUninstall() })
				return
			}
			install := primaryBtn("service-install", a.tr("安装内核服务"), pal).Disabled(a.serviceBlocked(kernels.Install))
			install.OnClick(func() {
				a.runServiceAction(a.tr("正在请求管理员权限以安装内核服务"), "内核服务已安装", kernels.Install)
			})
		})
	})
	ui.Column().Style(s.Gap(8)).Children(func() {
		ui.Text(a.tr("通过系统服务以管理员权限托管内核。TUN 模式自动通过内核服务运行，其他模式仍使用当前用户进程。")).
			Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
		ui.Text(a.tr("首次开启 TUN 时会自动请求管理员授权，安装或修复内核服务。服务可用后无需再次授权。")).
			Style(s.FontSize(fontPx(12.5)), s.TextColor(pal.textMuted))
	})
}
