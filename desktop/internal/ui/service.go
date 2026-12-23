// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/features/kernels"
	mygoadapter "github.com/YumeYucca/YumeBox/internal/infra/mygo"
	"github.com/YumeYucca/YumeBox/internal/model"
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

func (a *workspace) runServiceAction(action kernels.ServiceAction, title, toast string) {
	local := a.local.Peek()
	a.run(serviceScope(action, local), a.tr(title), func(ctx context.Context) (completion, error) {
		result, err := a.kernels.ChangeService(ctx, action, local)
		return func() {
			a.serviceStatus.Set(result.Status)
			a.serviceChecked = time.Now()
			if result.Stopped != nil {
				a.bind(nil, nil, *result.Stopped, false)
			}
			if result.Uninstalled {
				if mode := a.cfg.Peek().Network; model.UsesTun(mode) {
					a.restartAt = time.Time{}
					a.setNetworkMode(model.WithoutTun(mode))
				}
				if a.resume != nil {
					a.resume.network = model.WithoutTun(a.resume.network)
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

func (a *workspace) confirmServiceUninstall() {
	a.settings.confirm = &confirmation{
		open: true, title: a.tr("卸载内核服务？"), detail: a.tr("卸载会停止服务托管的内核，并关闭 TUN。"),
		action: a.tr("卸载"),
		run: func() {
			a.runServiceAction(kernels.Uninstall, "正在卸载内核服务", "内核服务已卸载")
		},
	}
	a.invalidate()
}

func (a *workspace) serviceControls(pal *palette, status model.ServiceStatus) {
	switch {
	case !status.Installed:
		primaryBtn("service-install", a.tr("安装内核服务"), pal).Disabled(a.serviceBlocked(kernels.Install)).OnClick(func() {
			a.runServiceAction(kernels.Install, "正在请求管理员权限以安装内核服务", "内核服务已安装")
		})
		return
	case status.NeedsRepair:
		primaryBtn("service-repair", a.tr("修复内核服务"), pal).Disabled(a.serviceBlocked(kernels.Install)).OnClick(func() {
			a.runServiceAction(kernels.Install, "正在请求管理员权限以修复内核服务", "内核服务已修复")
		})
	case status.Ready():
		actionBtn("service-restart", a.tr("重启内核服务"), pal).Disabled(a.serviceBlocked(kernels.Restart)).OnClick(func() {
			a.runServiceAction(kernels.Restart, "正在重启内核服务", "内核服务已重启")
		})
	default:
		primaryBtn("service-start", a.tr("启动内核服务"), pal).Disabled(a.serviceBlocked(kernels.Restart)).OnClick(func() {
			a.runServiceAction(kernels.Restart, "正在启动内核服务", "运行中")
		})
	}
	actionBtn("service-uninstall", a.tr("卸载内核服务"), pal).
		Disabled(a.serviceBlocked(kernels.Uninstall)).OnClick(a.confirmServiceUninstall)
}

func (a *workspace) settingsServicePage(pal *palette) {
	a.refreshServiceIfStale()
	status := a.serviceStatus.Get()
	settingsGroup(pal, a.tr("内核服务"), a.tr("仅 TUN 需要内核服务。开启 TUN 时会自动安装、启动或修复服务。"), func() {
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
		} else if status.Ready() {
			// A successful probe verifies the service bundle matches this app.
			detail = mygoadapter.BuildLabel()
		}
		var control func()
		if status.Supported {
			control = func() { a.serviceControls(pal, status) }
		}
		settingRow(pal, a.tr(a.serviceStatusText(status)), detail, control)
	})
}
