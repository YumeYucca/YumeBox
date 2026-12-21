//go:build linux

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

func runPlatformService(d *daemon) error {
	return serveForeground(d)
}

func systemdQuote(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func linuxUnit(exe string) string {
	return fmt.Sprintf(`[Unit]
Description=YumeBox Privileged Kernel Service
After=network.target

[Service]
Type=simple
ExecStart=%s --service
RuntimeDirectory=yumebox
RuntimeDirectoryMode=0755
Restart=on-failure
RestartSec=2

[Install]
WantedBy=multi-user.target
`, systemdQuote(exe))
}

func systemctl(ctx context.Context, args ...string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(runCtx, "systemctl", args...)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if runCtx.Err() != nil {
			return text, runCtx.Err()
		}
		if text != "" {
			return text, fmt.Errorf("systemctl %s 失败 · %w · %s", strings.Join(args, " "), err, text)
		}
		return text, fmt.Errorf("systemctl %s 失败 · %w", strings.Join(args, " "), err)
	}
	return text, nil
}

func installOSService(exe string) error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return errors.New("系统中没有 systemctl，无法安装 systemd 服务")
	}
	if err := writeFileAtomic(linuxUnitPath(), []byte(linuxUnit(exe)), 0o644); err != nil {
		return fmt.Errorf("写入 systemd 单元失败 · %w", err)
	}
	ctx := context.Background()
	if _, err := systemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	if _, err := systemctl(ctx, "enable", linuxUnitName); err != nil {
		return err
	}
	if _, err := systemctl(ctx, "restart", linuxUnitName); err != nil {
		return err
	}
	return nil
}

func restartOSService(exe string) error {
	if _, err := os.Stat(linuxUnitPath()); err != nil {
		return installOSService(exe)
	}
	return installOSService(exe)
}

func uninstallOSService() error {
	ctx := context.Background()
	if _, err := exec.LookPath("systemctl"); err == nil {
		_, _ = systemctl(ctx, "disable", "--now", linuxUnitName)
	}
	err := os.Remove(linuxUnitPath())
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if _, lookupErr := exec.LookPath("systemctl"); lookupErr == nil {
		_, _ = systemctl(ctx, "daemon-reload")
	}
	_ = os.Remove(socketPath())
	return err
}

func probePlatform() platformProbe {
	info, err := os.Stat(linuxUnitPath())
	if err != nil || !info.Mode().IsRegular() {
		return platformProbe{}
	}
	return platformProbe{Installed: true, Detail: "systemd"}
}

func reportElevate(_ string, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
