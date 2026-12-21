//go:build linux

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func elevateRun(ctx context.Context, exe string, args []string) (string, error) {
	pkexec, err := exec.LookPath("pkexec")
	if err != nil {
		return "", errors.New("未找到 pkexec (polkit)，无法请求管理员授权")
	}
	commandArgs := append([]string{exe}, args...)
	command := exec.CommandContext(ctx, pkexec, commandArgs...)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err == nil {
		return text, nil
	}
	if ctx.Err() != nil {
		return text, ctx.Err()
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		switch exitErr.ExitCode() {
		case 126:
			return text, errors.New("已取消管理员授权")
		case 127:
			return text, errors.New("管理员授权被拒绝")
		}
	}
	if text != "" {
		return text, fmt.Errorf("请求管理员授权失败 · %w · %s", err, text)
	}
	return text, fmt.Errorf("请求管理员授权失败 · %w", err)
}
