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

//go:build darwin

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

func xmlEscape(value string) string {
	replacer := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return replacer.Replace(value)
}

func darwinPlist(exe string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>%s</string>
	<key>ProgramArguments</key>
	<array>
		<string>%s</string>
		<string>--service</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<true/>
	<key>ProcessType</key>
	<string>Background</string>
</dict>
</plist>
`, xmlEscape(darwinLabel), xmlEscape(exe))
}

func launchctl(ctx context.Context, args ...string) (string, error) {
	runCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	command := exec.CommandContext(runCtx, "launchctl", args...)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err != nil {
		if runCtx.Err() != nil {
			return text, runCtx.Err()
		}
		return text, fmt.Errorf("launchctl %s 失败 · %w · %s", strings.Join(args, " "), err, text)
	}
	return text, nil
}

func installOSService(exe string, cfg installConfig) error {
	if _, err := exec.LookPath("launchctl"); err != nil {
		return errors.New("系统中没有 launchctl，无法安装 LaunchDaemon")
	}
	exe, err := stageBinaries(exe, cfg)
	if err != nil {
		return err
	}
	if err := writeFileAtomic(darwinPlistPath(), []byte(darwinPlist(exe)), 0o644); err != nil {
		return fmt.Errorf("写入 LaunchDaemon 配置失败 · %w", err)
	}
	ctx := context.Background()
	_, _ = launchctl(ctx, "bootout", "system/"+darwinLabel)
	if _, err := launchctl(ctx, "enable", "system/"+darwinLabel); err != nil {
		return err
	}
	_, err = launchctl(ctx, "bootstrap", "system", darwinPlistPath())
	return err
}

func uninstallOSService() error {
	ctx := context.Background()
	if _, err := launchctl(ctx, "bootout", "system/"+darwinLabel); err != nil {
		if _, check := launchctl(ctx, "print", "system/"+darwinLabel); check == nil || errors.Is(err, exec.ErrNotFound) {
			return err
		}
	}
	err := os.Remove(darwinPlistPath())
	if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	_ = os.Remove(socketPath())
	return err
}

func probePlatform() platformProbe {
	info, err := os.Stat(darwinPlistPath())
	if err != nil || !info.Mode().IsRegular() {
		return platformProbe{}
	}
	return platformProbe{Installed: true, Detail: "launchd"}
}

func reportElevate(_ string, err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return 0
}
