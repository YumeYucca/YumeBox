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

package process_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/config"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/process"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// SOCKS and mixed listeners need both protocols on the same port. A port
// assigned by the TCP allocator can be reserved or in use for UDP.
func reserveProxyPort(t *testing.T, udpHost string) (net.Listener, *net.UDPConn) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		tcp, err := net.Listen("tcp4", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		port := tcp.Addr().(*net.TCPAddr).Port
		var udp *net.UDPConn
		if udpHost != "" {
			udp, err = net.ListenUDP("udp4", &net.UDPAddr{IP: net.ParseIP(udpHost), Port: port})
			if err != nil {
				tcp.Close()
				// Windows can reserve consecutive blocks of UDP ports.
				if time.Now().After(deadline) {
					t.Fatalf("no common TCP/UDP port: %v", err)
				}
				continue
			}
		}
		t.Cleanup(func() {
			tcp.Close()
			if udp != nil {
				udp.Close()
			}
		})
		return tcp, udp
	}
}

func TestMihomoExplicitBind(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	// Reserve the same port on the default loopback. It must not prevent
	// another application from using an explicitly different local address.
	listener, udp := reserveProxyPort(t, "127.0.0.2")
	port := listener.Addr().(*net.TCPAddr).Port
	raw := fmt.Sprintf("allow-lan: yes\nbind-address: 127.0.0.2\nmixed-port: %d\nrules: ['MATCH,DIRECT']\n", port)
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 6*time.Second)
	defer cancel()
	spec, err := config.New(root, assets).Compile(ctx, model.Profile{
		ID: "11111111-1111-4111-8111-111111111111", Content: []byte(raw),
	}, "", model.Defaults(), nil)
	if err != nil {
		t.Fatal(err)
	}
	udp.Close() // Keep only the conflicting TCP socket on 127.0.0.1.
	proc, err := process.New(root).Launch(ctx, spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Stop()
	if model.UsesSystemProxy(spec.State.Mode) {
		t.Fatal("system proxy would be pointed at an unrelated listener")
	}
	conn, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.2:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
}

// Mihomo opens its listeners before tunnel.OnRunning. A SOCKS handshake can
// succeed while the tunnel still closes the first forwarded connection.
func waitForForwarding(ctx context.Context, client *http.Client, target string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return err
	}
	for {
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode != http.StatusNoContent {
				return fmt.Errorf("unexpected origin status %d", resp.StatusCode)
			}
			return nil
		}
		if !errors.Is(err, io.EOF) && !errors.Is(err, syscall.ECONNRESET) {
			return err
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for forwarding: %w (last request: %v)", ctx.Err(), err)
		case <-time.After(25 * time.Millisecond):
		}
	}
}

func TestWaitForForwarding(t *testing.T) {
	var calls atomic.Int32
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		switch calls.Add(1) {
		case 1:
			panic(http.ErrAbortHandler) // Close without a response, like a starting tunnel.
		case 2:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusBadGateway)
		}
	}))
	defer origin.Close()
	if err := waitForForwarding(t.Context(), origin.Client(), origin.URL); err != nil {
		t.Fatal(err)
	}
	if err := waitForForwarding(t.Context(), origin.Client(), origin.URL); err == nil || calls.Load() != 3 {
		t.Fatalf("expected immediate failure on a bad status, got %v after %d requests", err, calls.Load())
	}
}

func TestMihomoSeparateProxyPorts(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer origin.Close()
	for _, c := range []struct {
		name, mode  string
		http, socks bool
	}{
		{"HTTP only", "manual", true, false},
		{"SOCKS only", "auto", false, true},
		{"separate", "auto", true, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			var reservations []io.Closer
			port := func(enabled bool, udpHost string) int {
				if !enabled {
					return 0
				}
				tcp, udp := reserveProxyPort(t, udpHost)
				reservations = append(reservations, tcp)
				if udp != nil {
					reservations = append(reservations, udp)
				}
				return tcp.Addr().(*net.TCPAddr).Port
			}
			httpPort, socksPort := port(c.http, ""), port(c.socks, "127.0.0.1")
			raw := fmt.Sprintf("mixed-port: 0\nport: %d\nsocks-port: %d\nrules: ['MATCH,DIRECT']\n", httpPort, socksPort)
			root := t.TempDir()
			ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
			defer cancel()
			cfg := model.Defaults()
			cfg.Proxy.Mode = c.mode
			spec, err := config.New(root, assets).Compile(ctx, model.Profile{
				ID: "11111111-1111-4111-8111-111111111111", Content: []byte(raw),
			}, "", cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			want := model.ProxyPorts{HTTP: httpPort, SOCKS: socksPort}
			if got := spec.State.LocalProxyPorts(); got != want || spec.State.Mode != model.System || string(spec.Config) != raw {
				t.Fatalf("compiled launch: proxy ports %+v, mode %s", got, spec.State.Mode)
			}
			for _, socket := range reservations {
				socket.Close()
			}
			proc, err := process.New(root).Launch(ctx, spec, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer proc.Stop()
			if active, err := proc.ProxyPorts(ctx, spec.State); err != nil || active != want {
				t.Fatalf("active proxy ports %+v, want %+v (%v)", active, want, err)
			}
			for scheme, proxyPort := range map[string]int{"http": httpPort, "socks5": socksPort} {
				if proxyPort == 0 {
					continue
				}
				proxy := &url.URL{Scheme: scheme, Host: spec.State.ProxyAddress(proxyPort)}
				transport := &http.Transport{Proxy: http.ProxyURL(proxy)}
				err := waitForForwarding(ctx, &http.Client{Transport: transport}, origin.URL)
				transport.CloseIdleConnections()
				if err != nil {
					t.Fatalf("%s proxy %s: %v", scheme, proxy.Host, err)
				}
			}
		})
	}
}

func TestMihomoCoreOnlyIgnoresUnavailableAuxiliaryPort(t *testing.T) {
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()

	raw := fmt.Sprintf("port: %d\nmixed-port: 0\nrules: ['MATCH,DIRECT']\n", listener.Addr().(*net.TCPAddr).Port)
	root := t.TempDir()
	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Second)
	defer cancel()
	cfg := model.Defaults()
	cfg.Network = model.CoreOnly
	spec, err := config.New(root, assets).Compile(ctx, model.Profile{
		ID: "11111111-1111-4111-8111-111111111111", Content: []byte(raw),
	}, "", cfg, nil)
	if err != nil {
		t.Fatal(err)
	}
	proc, err := process.New(root).Launch(ctx, spec, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer proc.Stop()
	if active, err := proc.ProxyPorts(ctx, spec.State); err != nil || active != (model.ProxyPorts{}) {
		t.Fatalf("occupied port is not a kernel listener: %+v (%v)", active, err)
	}
}

func TestMihomoIPC(t *testing.T) {
	t.Setenv("CLASH_OVERRIDE_SECRET", "ignored-env-secret")
	t.Setenv("CLASH_OVERRIDE_EXTERNAL_CONTROLLER", "127.0.0.1:0")
	assets := os.Getenv("YUMEBOX_TEST_CORE_DIR")
	if assets == "" {
		t.Skip("set YUMEBOX_TEST_CORE_DIR to a directory containing mihomo-alpha")
	}
	for _, external := range []bool{false, true} {
		t.Run(fmt.Sprintf("external=%t", external), func(t *testing.T) {
			root := t.TempDir()
			ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
			defer cancel()
			cfg := model.Defaults()
			cfg.Network = model.CoreOnly
			p := model.Profile{ID: "11111111-1111-4111-8111-111111111111", Content: []byte("# 原始配置\r\nmode: rule\r\nbase: &rules ['MATCH,DIRECT']\r\nrules: *rules\r\n")}
			var addr string
			if external {
				port, err := model.AvailablePort(0)
				if err != nil {
					t.Fatal(err)
				}
				addr = fmt.Sprintf("127.0.0.1:%d", port)
				p.Content = append(p.Content, []byte("external-controller: "+addr+"\nsecret: fixture\n")...)
			}
			spec, err := config.New(root, assets).Compile(ctx, p, "", cfg, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !kernel.ValidEndpoint(spec.State.Endpoint) || spec.State.Port != 0 {
				t.Fatal("invalid IPC-only state")
			}
			if !bytes.Equal(spec.Config, p.Content) {
				t.Fatal("launch changed the source YAML")
			}
			cmd := kernel.Command(ctx, spec.Executable, spec.Home, spec.Config, false)
			stdin, err := io.ReadAll(cmd.Stdin)
			if err != nil || !bytes.Equal(stdin, p.Content) {
				t.Fatal("kernel stdin differs from profile")
			}
			proc, err := process.New(root).Launch(ctx, spec, nil)
			if err != nil {
				t.Fatal(err)
			}
			defer proc.Stop()
			local, err := controller.NewIPC(spec.State.Endpoint)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = local.Read(ctx); err != nil {
				t.Fatal(err)
			}
			raw := bytes.Replace(p.Content, []byte("mode: rule"), []byte("mode: direct"), 1)
			if err = proc.Reload(ctx, raw); err != nil {
				t.Fatal(err)
			}
			if snap, err := local.Read(ctx); err != nil || snap.Mode != "direct" {
				t.Fatalf("IPC reload failed: %v", err)
			}
			if err = proc.Reload(ctx, []byte("invalid: [")); err == nil {
				t.Fatal("invalid YAML was accepted")
			}
			if snap, err := local.Read(ctx); err != nil || snap.Mode != "direct" {
				t.Fatalf("failed reload did not restore the last good YAML: %v", err)
			}
			if external {
				noKey, _ := controller.Open(addr, "")
				withKey, _ := controller.Open(addr, "fixture")
				if noKey.Reachable(ctx) || !withKey.Reachable(ctx) {
					t.Fatal("external authentication did not follow the profile")
				}
			}
		})
	}
}
