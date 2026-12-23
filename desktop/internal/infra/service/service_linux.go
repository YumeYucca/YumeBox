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

//go:build linux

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

func installOSService(exe string, cfg installConfig) error {
	if _, err := exec.LookPath("systemctl"); err != nil {
		return errors.New("系统中没有 systemctl，无法安装 systemd 服务")
	}
	exe, err := stageBinaries(exe, cfg)
	if err != nil {
		return err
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

func uninstallOSService() error {
	ctx := context.Background()
	if _, err := os.Stat(linuxUnitPath()); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if _, err := systemctl(ctx, "disable", "--now", linuxUnitName); err != nil {
		return err
	}
	if err := os.Remove(linuxUnitPath()); err != nil {
		return err
	}
	_, err := systemctl(ctx, "daemon-reload")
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
