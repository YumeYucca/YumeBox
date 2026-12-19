// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"context"
	"errors"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"os/exec"
)

const Tun = "TUN（实验）"

// Tunnel binds one authorized helper and one inherited descriptor to a core.
type Tunnel interface {
	Attach(*exec.Cmd)
	Activate(context.Context, int) error
	Done() <-chan struct{}
	Close() error
}

// The descriptor number corresponds to the first ExtraFiles entry. Route
// ownership stays with the authorized helper for the entire session.
func ApplyTun(config map[string]any, opts storage.TunnelSettings) error {
	if opts.MTU < 1280 || opts.MTU > 9000 || (opts.Stack != "gvisor" && opts.Stack != "mixed" && opts.Stack != "system") {
		return errors.New("无效的 TUN 协议栈或 MTU")
	}
	config["ipv6"] = opts.IPv6
	tunnel := map[string]any{
		"enable":                true,
		"device":                "yume0",
		"file-descriptor":       3,
		"stack":                 opts.Stack,
		"auto-route":            false,
		"auto-detect-interface": true,
		"mtu":                   opts.MTU,
		"dns-mode":              "disabled",
	}

	tunnel["dns-hijack"] = []string{}
	if opts.DNS {
		servers := []string{"0.0.0.0:53"}
		if opts.IPv6 {
			servers = append(servers, "[::]:53")
		}
		tunnel["dns-hijack"] = servers
		dns, ok := config["dns"].(map[string]any)
		if !ok {
			dns = map[string]any{}
			config["dns"] = dns
		}
		dns["enable"] = true
		dns["ipv6"] = opts.IPv6
		delete(dns, "listen")
	}
	config["tun"] = tunnel
	return nil
}
