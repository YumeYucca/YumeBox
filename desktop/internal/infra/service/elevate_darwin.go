//go:build darwin

// SPDX-License-Identifier: AGPL-3.0-only

package service

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func shellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func appleScriptQuote(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func elevateRun(ctx context.Context, exe string, args []string) (string, error) {
	parts := make([]string, 0, len(args)+1)
	parts = append(parts, shellQuote(exe))
	for _, arg := range args {
		parts = append(parts, shellQuote(arg))
	}
	script := "do shell script " + appleScriptQuote(strings.Join(parts, " ")) + " with administrator privileges"
	command := exec.CommandContext(ctx, "osascript", "-e", script)
	output, err := command.CombinedOutput()
	text := strings.TrimSpace(string(output))
	if err == nil {
		return text, nil
	}
	if ctx.Err() != nil {
		return text, ctx.Err()
	}
	if strings.Contains(text, "-128") || strings.Contains(strings.ToLower(text), "user canceled") {
		return text, errors.New("已取消管理员授权")
	}
	if text != "" {
		return text, fmt.Errorf("请求管理员授权失败 · %w · %s", err, text)
	}
	return text, fmt.Errorf("请求管理员授权失败 · %w", err)
}
