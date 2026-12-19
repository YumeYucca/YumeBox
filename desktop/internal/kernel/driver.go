// SPDX-License-Identifier: AGPL-3.0-only
package kernel

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
)

// Adapt runs after shared runtime patches and before both inspection and validation.
func (d Driver) Adapt(config map[string]any, preview bool) error {
	switch d {
	case Mihomo:
		return nil
	case ClashRS:
		config["mmdb"] = "country.mmdb"
	case MeowRS:
		delete(config, "mmdb")
	default:
		return errors.New("不支持所选内核")
	}
	// Rust cores can allocate an ephemeral listener for an explicit zero port.
	if preview {
		delete(config, "mixed-port")
	}
	return nil
}

// The caller owns release until Start or Run has returned. Only validation uses
// the request context as the command lifetime, a live core belongs to Coordinator.
func (d Driver) Command(ctx context.Context, executable, home string, raw []byte, validate bool) (*exec.Cmd, func(), error) {
	args := []string{"-d", home, "-f", "-"}
	switch d {
	case Mihomo:
	case ClashRS:
		args[3] = "/proc/self/fd/0"
		args = append(args, "--compatibility")
	case MeowRS:
		args[3] = "/proc/self/fd/0"
	default:
		return nil, nil, errors.New("未知内核驱动")
	}
	if validate {
		args = append(args, "-t")
	} else {
		ctx = context.Background()
	}
	cmd := exec.CommandContext(ctx, executable, args...)
	if d == Mihomo {
		cmd.Stdin = bytes.NewReader(raw)
		return cmd, func() {}, nil
	}
	file, err := memoryConfig(raw)
	if err != nil {
		return nil, nil, err
	}
	cmd.Dir = home
	cmd.Stdin = file
	return cmd, func() { _ = file.Close() }, nil
}
