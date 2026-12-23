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
		return "", ErrElevationCanceled
	}
	if text != "" {
		return text, fmt.Errorf("请求管理员授权失败 · %w · %s", err, text)
	}
	return text, fmt.Errorf("请求管理员授权失败 · %w", err)
}
