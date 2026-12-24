// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

type platformProbe struct {
	Installed bool
	Running   bool
	Detail    string
}

// Manager owns installation, elevation and status probing of the platform
// privileged service for one user data directory.
type Manager struct {
	UserRoot   string
	OnProgress func(context.Context, string)
}

func NewManager(userRoot string) *Manager { return &Manager{UserRoot: userRoot} }

// Supported reports whether the privileged service exists on this platform.
func (m *Manager) Supported() bool { return Supported() }

func (m *Manager) Status() model.ServiceStatus {
	status := model.ServiceStatus{Supported: Supported()}
	if !status.Supported {
		return status
	}
	probe := probePlatform()
	status.Installed, status.Running, status.Detail = probe.Installed, probe.Running, probe.Detail
	if !status.Installed {
		return status
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	err := NewClient(m.UserRoot).Ping(ctx)
	switch {
	case err == nil:
		status.Running = true
		if status.Detail == "运行中" {
			status.Detail = ""
		}
	case errors.Is(err, errOutdated):
		status.NeedsRepair = true
		status.Detail = errOutdated.Error()
	case errors.Is(err, os.ErrPermission):
		status.NeedsRepair = true
		status.Detail = "当前用户无权连接内核服务"
	case probe.Running || !errors.Is(err, ErrUnavailable):
		status.NeedsRepair = true
		status.Detail = "未响应"
	}
	return status
}

func (m *Manager) progress(ctx context.Context, message string) {
	if m.OnProgress != nil {
		m.OnProgress(ctx, message)
	}
}

// Only an explicit kernel launch may request elevation. Background probes
// report a broken installation without prompting the user.
func (m *Manager) ensureReady(ctx context.Context) error {
	status := m.Status()
	switch {
	case !status.Supported:
		return errors.New("当前平台不支持内核服务")
	case status.Ready():
		return nil
	case !status.Installed:
		m.progress(ctx, "正在请求管理员权限以安装内核服务")
		return m.Install(ctx)
	case status.NeedsRepair:
		m.progress(ctx, "正在请求管理员权限以修复内核服务")
		return m.Install(ctx)
	default:
		m.progress(ctx, "正在启动内核服务")
		return m.Restart(ctx)
	}
}

func (m *Manager) Install(ctx context.Context) error {
	return m.runElevated(ctx, "install")
}

func (m *Manager) Restart(ctx context.Context) error {
	return m.runElevated(ctx, "restart")
}

func (m *Manager) Uninstall(ctx context.Context) error {
	if err := m.runElevated(ctx, "uninstall"); err != nil {
		return err
	}
	_ = os.Remove(TokenPath(m.UserRoot))
	return nil
}

func (m *Manager) runElevated(ctx context.Context, action string) error {
	if !Supported() {
		return errors.New("当前平台不支持内核服务")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if action != "uninstall" {
		if _, err := ensureToken(m.UserRoot); err != nil {
			return fmt.Errorf("创建服务令牌失败 · %w", err)
		}
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, resolveErr := filepath.EvalSymlinks(exe); resolveErr == nil {
		exe = resolved
	}
	output, err := elevateRun(ctx, exe, []string{"--elevate", action, "--data-root", m.UserRoot})
	if err != nil {
		if text := strings.TrimSpace(output); text != "" {
			if strings.Contains(text, err.Error()) {
				return err
			}
			return fmt.Errorf("%w · %s", err, text)
		}
		return err
	}
	if action == "uninstall" {
		return nil
	}
	// An administrator can reach a pipe that denies the desktop user.
	// Confirm readiness from the same session that will launch the kernel.
	m.progress(ctx, "正在验证内核服务")
	if err := waitService(ctx, m.UserRoot, 12*time.Second); err != nil {
		return fmt.Errorf("内核服务已注册，但桌面端连接失败 · %w", err)
	}
	return nil
}

var _ ports.ServiceControl = (*Manager)(nil)
