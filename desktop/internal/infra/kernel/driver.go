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
	"errors"
	"os/exec"
	"path/filepath"
	"slices"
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
	// Mihomo also accepts controller, secret and UI overrides from the
	// parent environment. A launch from a shell must use the same YAML.
	env := slices.DeleteFunc(cmd.Environ(), func(item string) bool {
		key, _, _ := strings.Cut(item, "=")
		return strings.HasPrefix(strings.ToUpper(key), "CLASH_OVERRIDE_")
	})
	cmd.Env = append(env, "CLASH_HOME_DIR="+home, "CLASH_CONFIG_STRING=")
	cmd.Stdin = bytes.NewReader(raw)
	return cmd
}

// Validate runs the official Mihomo binary in config-test mode.
func Validate(ctx context.Context, executable, home string, raw []byte) error {
	out, err := Command(ctx, executable, home, raw, true).CombinedOutput()
	if err == nil {
		return nil
	}
	if detail := validateDetail(out); detail != "" {
		return errors.New(detail)
	}
	return err
}

func validateDetail(out []byte) string {
	var lines []string
	for _, rawLine := range strings.Split(string(out), "\n") {
		line := strings.TrimSpace(rawLine)
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		return ""
	}
	if len(lines) > 2 {
		lines = lines[len(lines)-2:]
	}
	text := strings.Join(lines, " | ")
	return trimTailRunes(text, 240)
}

func trimTailRunes(text string, limit int) string {
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[len(runes)-limit:])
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
