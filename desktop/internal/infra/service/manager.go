// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type platformProbe struct {
	Installed bool
	Running   bool
	Detail    string
}

// Manager owns installation, elevation and status probing of the platform
// privileged service for one user data directory.
type Manager struct {
	UserRoot string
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
	if _, err := readToken(m.UserRoot); err != nil {
		status.Running = false
		status.Detail = "等待安装"
		return status
	}
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()
	if err := NewClient(m.UserRoot).Ping(ctx); err == nil {
		status.Running = true
		if status.Detail == "" || status.Detail == "未响应" {
			status.Detail = ""
		}
	} else {
		status.Running = false
		status.Detail = "未响应"
	}
	return status
}

func (m *Manager) Install(ctx context.Context) error {
	return m.runElevated(ctx, "install")
}

func (m *Manager) Restart(ctx context.Context) error {
	return m.runElevated(ctx, "restart")
}

func (m *Manager) Uninstall(ctx context.Context) error {
	if !Supported() {
		return errors.New("当前平台不支持内核服务")
	}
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
	if _, err := ensureToken(m.UserRoot); err != nil {
		return fmt.Errorf("创建服务令牌失败 · %w", err)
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
	return nil
}

var _ ports.ServiceControl = (*Manager)(nil)
