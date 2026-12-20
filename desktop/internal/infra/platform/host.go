// SPDX-License-Identifier: AGPL-3.0-only

package platform

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/ports"
)

// Host adapts platform network operations to ports.HostNetwork.
type Host struct{ Root string }

func (h Host) ApplyProxy(ctx context.Context, port int) error {
	return Proxy{Root: h.Root}.Apply(ctx, port)
}
func (h Host) RestoreProxy(ctx context.Context) error { return Proxy{Root: h.Root}.Restore(ctx) }
func (h Host) ProxyPending() bool                     { return Proxy{Root: h.Root}.Pending() }

var _ ports.HostNetwork = Host{}
