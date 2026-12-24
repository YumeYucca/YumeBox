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

package platform

import (
	"context"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

// The coordinator serializes host changes. PAC must live as long as the lease,
// not just until the task that enabled it finishes.
type Host struct {
	Root string
	pac  *http.Server
}

func (h *Host) ApplyProxy(ctx context.Context, port int, options model.SystemProxySettings) error {
	if options.Mode == "auto" && options.Script == "" {
		options.Script = model.DefaultPAC
	} else if options.Mode == "manual" && options.Bypass == "" {
		options.Bypass = model.DefaultBypass()
	}
	if err := options.Validate(); err != nil {
		return err
	}
	var server *http.Server
	var url string
	if options.Mode == "auto" {
		listener, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			return err
		}
		addr := listener.Addr().String()
		url = "http://" + addr + "/proxy.pac"
		script := strings.ReplaceAll(options.Script, "%mixed-port%", strconv.Itoa(port))
		server = &http.Server{
			ReadHeaderTimeout: 3 * time.Second,
			WriteTimeout:      5 * time.Second,
			IdleTimeout:       10 * time.Second,
			Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Host != addr || r.URL.Path != "/proxy.pac" || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", "application/x-ns-proxy-autoconfig")
				w.Header().Set("Cache-Control", "no-store")
				w.Header().Set("X-Content-Type-Options", "nosniff")
				_, _ = io.WriteString(w, script)
			}),
		}
		go server.Serve(listener)
	}
	if err := (Proxy{Root: h.Root}).Apply(ctx, port, options, url); err != nil {
		if server != nil {
			server.Close()
		}
		return err
	}
	if h.pac != nil {
		h.pac.Close()
	}
	h.pac = server
	return nil
}

func (h *Host) RestoreProxy(ctx context.Context) error {
	if err := (Proxy{Root: h.Root}).Restore(ctx); err != nil {
		return err
	}
	if h.pac != nil {
		h.pac.Close()
		h.pac = nil
	}
	return nil
}

func (h *Host) ProxyPending() bool { return Proxy{Root: h.Root}.Pending() }

var _ ports.HostNetwork = (*Host)(nil)
