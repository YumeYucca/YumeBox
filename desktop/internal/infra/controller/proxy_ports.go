// This file is part of YumeBox.
// SPDX-License-Identifier: AGPL-3.0-or-later

package controller

import (
	"context"
	"net"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// A TCP connection alone cannot distinguish the kernel from another local process.
func (c *Client) ProxyPorts(ctx context.Context, state model.State) (model.ProxyPorts, error) {
	expected := state.LocalProxyPorts()
	if expected == (model.ProxyPorts{}) {
		return expected, nil
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var active struct {
		Mixed    int    `json:"mixed-port"`
		HTTP     int    `json:"port"`
		SOCKS    int    `json:"socks-port"`
		AllowLAN bool   `json:"allow-lan"`
		Bind     string `json:"bind-address"`
	}
	if err := c.Configs(ctx, &active); err != nil {
		return model.ProxyPorts{}, err
	}
	if active.AllowLAN {
		switch active.Bind {
		case "", "*", "0.0.0.0", "127.0.0.1", "localhost":
		default:
			return model.ProxyPorts{}, nil
		}
	}

	dialer := net.Dialer{Timeout: time.Second}
	verify := func(want, bound int) int {
		if want == 0 || want != bound {
			return 0
		}
		conn, err := dialer.DialContext(ctx, "tcp4", state.ProxyAddress(want))
		if err != nil {
			return 0
		}
		conn.Close()
		return want
	}
	if state.Port != 0 {
		port := verify(state.Port, active.Mixed)
		return model.ProxyPorts{HTTP: port, SOCKS: port}, nil
	}
	return model.ProxyPorts{HTTP: verify(expected.HTTP, active.HTTP), SOCKS: verify(expected.SOCKS, active.SOCKS)}, nil
}
