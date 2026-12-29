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
	"path/filepath"
	"strings"
)

func elevationExecutable(exe string) string {
	// Root cannot use the desktop user's FUSE mount. Relaunch the image
	// so it gets its own mount, but keep using extracted binaries as-is.
	image, dir := os.Getenv("APPIMAGE"), filepath.Dir(exe)
	if filepath.IsAbs(image) && strings.HasPrefix(filepath.Base(dir), ".mount_") &&
		filepath.Clean(os.Getenv("APPDIR")) == dir {
		return image
	}
	return exe
}

// Exit 127 also covers execution errors. Suppress automatic authorization
// retries without telling the user that access was necessarily denied.
type pkexecFailure struct{}

func (pkexecFailure) Error() string { return "pkexec (127)" }
func (pkexecFailure) Unwrap() error { return ErrElevationDenied }

func elevateRun(ctx context.Context, exe string, args []string) (string, error) {
	pkexec, err := exec.LookPath("pkexec")
	if err != nil {
		return "", errors.New("未找到 pkexec (polkit)，无法请求管理员授权")
	}
	commandArgs := append([]string{elevationExecutable(exe)}, args...)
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
			return "", ErrElevationCanceled
		case 127:
			return text, pkexecFailure{}
		}
	}
	return text, fmt.Errorf("请求管理员授权失败 · %w", err)
}
