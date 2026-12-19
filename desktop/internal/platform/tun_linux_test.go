// SPDX-License-Identifier: AGPL-3.0-only
package platform

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/YumeYucca/YumeBox-Desktop/internal/override"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The namespace contains only loopback and a dummy egress. Without the TUN
// route the documentation-only destination is unreachable. The HTTP proxy is
// an in-process fixture, so no external traffic is generated.
func TestTunnelNamespace(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" || os.Getenv("YUME_TEST_TUN") != "1" {
		t.Skip("requires Linux user and network namespaces")
	}
	if os.Getenv("YUME_NS_PARENT") == "" {
		exe, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		ns, err := os.Readlink("/proc/self/ns/net")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "unshare", "--user", "--map-root-user", "--net", exe, "-test.run=^TestTunnelNamespace$", "-test.v", "-test.timeout=25s")
		cmd.Env = []string{"YUME_NS_PARENT=" + ns, "PATH=/usr/bin:/bin", "YUME_TEST_TUN=1", "YUME_TEST_ASSETS=" + assets}
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		t.Log(string(out))
		return
	}
	ns, err := os.Readlink("/proc/self/ns/net")
	if err != nil || ns == os.Getenv("YUME_NS_PARENT") || os.Geteuid() != 0 {
		t.Fatal("not isolated")
	}
	interfaces, err := net.Interfaces()
	if err != nil || len(interfaces) != 1 || interfaces[0].Name != "lo" {
		t.Fatal("expected empty network namespace")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 18*time.Second)
	defer cancel()
	ip := func(args ...string) string {
		t.Helper()
		out, err := exec.CommandContext(ctx, "/usr/bin/ip", args...).CombinedOutput()
		if err != nil {
			t.Fatalf("ip %v: %s", args, out)
		}
		return string(out)
	}
	ip("link", "set", "lo", "up")
	ip("link", "add", "test0", "type", "dummy")
	ip("addr", "add", "192.0.2.1/24", "dev", "test0")
	ip("link", "set", "test0", "up")
	ip("route", "add", "default", "via", "192.0.2.254", "dev", "test0")
	helper := exec.CommandContext(ctx, filepath.Join(assets, "yumebox-service"))
	helper.Env = []string{"PKEXEC_UID=0"}
	helper.Stderr = os.Stderr
	opts := storage.TunnelSettings{MTU: 1380, Stack: "gvisor", IPv6: true, DNS: true}
	lease, err := launchService(ctx, helper, opts)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if lease != nil {
			lease.Close()
		}
	}()
	if strings.Contains(ip("-4", "rule", "show"), "20246") {
		t.Fatal("early activation")
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	target := make(chan string, 3)
	for range 3 {
		go func() {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			defer conn.Close()
			conn.SetDeadline(time.Now().Add(10 * time.Second))
			rd := bufio.NewReader(conn)
			connect, err := http.ReadRequest(rd)
			if err != nil {
				return
			}
			if connect.Method != "CONNECT" {
				return
			}
			target <- connect.Host
			fmt.Fprint(conn, "HTTP/1.1 200 Connection established\r\n\r\n")
			if _, err = http.ReadRequest(rd); err == nil {
				fmt.Fprint(conn, "HTTP/1.1 200 OK\r\nContent-Length: 6\r\nConnection: close\r\n\r\nyumeok")
			}
		}()
	}
	control, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	endpoint := control.Addr().String()
	control.Close()
	config := map[string]any{"mode": "rule", "external-controller": endpoint, "dns": map[string]any{"enhanced-mode": "fake-ip", "fake-ip-range": "198.18.0.1/16", "nameserver": []string{"192.0.2.53"}}, "proxies": []any{map[string]any{"name": "demo", "type": "http", "server": "127.0.0.1", "port": listener.Addr().(*net.TCPAddr).Port}}, "rules": []any{"MATCH,demo"}}
	// Only the test application is allowed to take the demo route. A different
	// process must bypass the demo target even for the same destination.
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := override.ApplyAccess(config, override.AccessOnly, exe); err != nil {
		t.Fatal(err)
	}
	if err := ApplyTun(config, opts); err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(config)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(assets, "mihomo"), "-d", t.TempDir(), "-f", "-")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = strings.NewReader(string(body))
	lease.Attach(cmd)
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			cmd.Process.Kill()
			cmd.Wait()
		}
	}()
	client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}, Timeout: 5 * time.Second}
	for ctx.Err() == nil {
		resp, err := client.Get("http://" + endpoint + "/configs")
		if err == nil {
			var active struct{ Tun struct{ Enable bool } }
			err = json.NewDecoder(resp.Body).Decode(&active)
			resp.Body.Close()
			if err != nil || !active.Tun.Enable {
				t.Fatal("TUN not active", err)
			}
			break
		}
		time.Sleep(60 * time.Millisecond)
	}
	if err := lease.Activate(ctx, cmd.Process.Pid); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(ip("-4", "route", "get", "198.51.100.45"), "dev yume0") {
		t.Fatal("tunnel route missing")
	}
	if !strings.Contains(ip("-6", "route", "get", "2001:db8::45"), "dev yume0") || !strings.Contains(ip("link", "show", "yume0"), "mtu 1380") {
		t.Fatal("missing IPv6 route or MTU")
	}
	for _, host := range []string{"198.51.100.45", "[2001:db8::45]"} {
		resp, err := client.Get("http://" + host + "/")
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(resp.Body)
		resp.Body.Close()
		if err != nil || string(data) != "yumeok" {
			t.Fatalf("unexpected response %s: %v", data, err)
		}
		if got := <-target; got != host+":80" {
			t.Fatal(got)
		}
	}
	if _, err := os.Stat("/usr/bin/curl"); err == nil {
		probe := exec.CommandContext(ctx, "/usr/bin/curl", "-q", "--noproxy", "*", "--max-time", "1", "--silent", "http://198.51.100.45/")
		data, err := probe.Output()
		if err == nil || len(data) != 0 {
			t.Fatal("unlisted curl reached proxy target")
		}
		var failed *exec.ExitError
		if !errors.As(err, &failed) || (failed.ExitCode() != 28 && failed.ExitCode() != 7) {
			t.Fatalf("unexpected curl error: %v", err)
		}
		select {
		case got := <-target:
			t.Fatalf("unlisted process sent to demo: %s", got)
		default:
		}
		t.Log("verified TUN split between the test executable and curl")
	}
	resolver := net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, "192.0.2.53:53")
	}}
	ips, err := resolver.LookupIP(ctx, "ip4", "test.yumebox.example.")
	if err != nil || len(ips) == 0 || !strings.HasPrefix(ips[0].String(), "198.18.") {
		t.Fatalf("DNS hijack: %v %v", ips, err)
	}
	cmd.Process.Signal(os.Interrupt)
	cmd.Wait()
	if err = lease.Close(); err != nil {
		t.Fatal(err)
	}
	lease = nil
	if strings.Contains(ip("-6", "rule", "show"), "20246") || strings.Contains(ip("-4", "rule", "show"), "20246") || !strings.Contains(ip("-4", "route", "get", "198.51.100.45"), "dev test0") {
		t.Fatal("policy not released")
	}
	if _, err = net.InterfaceByName("yume0"); err == nil {
		t.Fatal("device remains")
	}
}
