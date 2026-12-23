// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"time"

	"github.com/YumeYucca/YumeBox/internal/features/kernels"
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

func serviceScope(local model.State) taskScope {
	scope := runtimeTask | serviceTask
	if kernels.Managed(local) {
		scope |= libraryTask // relaunch reads the selected profile
	}
	return scope
}

func (a *workspace) installService() {
	local := a.local.Peek()
	a.run(serviceScope(local), a.tr("正在请求管理员权限以安装内核服务"), func(ctx context.Context) (completion, error) {
		result, err := a.kernels.Install(ctx, local)
		return func() {
			a.serviceStatus.Set(result.Status)
			a.serviceChecked = time.Now()
			if result.Stopped != nil {
				a.bind(nil, nil, *result.Stopped, false)
				if err == nil && !a.stopPending && ctx.Err() == nil {
					a.launchCurrent()
				}
			}
			if err == nil {
				a.settings.toast.Set(a.tr("内核服务已安装"))
			}
		}, err
	})
}

func (a *workspace) settingsServicePage(pal *palette) {
	a.refreshServiceIfStale()
	status := a.serviceStatus.Get()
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
		var control func()
		if status.Supported && !status.Installed {
			control = func() {
				primaryBtn("service-install", a.tr("安装内核服务"), pal).
					Disabled(func() bool { return a.running(serviceScope(a.local.Get())) }).
					OnClick(a.installService)
			}
		}
		settingRow(pal, a.tr(a.serviceStatusText(status)), detail, control)
	})
}
