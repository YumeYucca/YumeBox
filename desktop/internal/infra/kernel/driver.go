// SPDX-License-Identifier: AGPL-3.0-only

package kernel

import (
	"bytes"
	"context"
	"os/exec"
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
	cmd.Stdin = bytes.NewReader(raw)
	return cmd
}

// Validate runs the official Mihomo binary in config-test mode.
func Validate(ctx context.Context, executable, home string, raw []byte) error {
	return Command(ctx, executable, home, raw, true).Run()
}

// Version asks the official Mihomo binary for its version banner.
func Version(ctx context.Context, executable string) (string, error) {
	out, err := newCommand(ctx, executable, "-v").Output()
	if err != nil {
		return "", err
	}
	line, _, _ := strings.Cut(strings.TrimSpace(string(out)), "\n")
	return strings.TrimSpace(line), nil
}
