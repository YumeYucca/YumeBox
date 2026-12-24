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

package kernel

import (
	"bytes"
	"context"
	"os/exec"
	"path/filepath"
	"strings"
)

func newCommand(ctx context.Context, executable string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, executable, args...)
	hideConsole(cmd)
	return cmd
}

// Command builds the official Mihomo executable invocation. Configuration is
// streamed over stdin with -f - so no decrypted config is written to disk.
func Command(ctx context.Context, executable, home string, raw []byte, validate bool) *exec.Cmd {
	args := []string{"-d", home, "-f", "-"}
	if validate {
		args = append(args, "-t")
	}
	cmd := newCommand(ctx, executable, args...)
	cmd.Dir = home
	cmd.Env = append(cmd.Environ(), "CLASH_HOME_DIR="+home, "CLASH_CONFIG_STRING=")
	cmd.Stdin = bytes.NewReader(raw)
	return cmd
}

// Validate runs the official Mihomo binary in config-test mode.
func Validate(ctx context.Context, executable, home string, raw []byte) error {
	return Command(ctx, executable, home, raw, true).Run()
}

// Version asks the official Mihomo binary for its version banner.
func Version(ctx context.Context, executable string) (string, error) {
	out, err := newCommand(ctx, executable, "-d", filepath.Dir(executable), "-v").Output()
	if err != nil {
		return "", err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(line), nil
}
