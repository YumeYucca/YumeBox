// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/YumeYucca/YumeBox-Desktop/internal/kernel"
	"github.com/YumeYucca/YumeBox-Desktop/internal/override"
	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRealCore(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("run the desktop integration target")
	}
	p := profile.New("测试")
	p.Content = []byte("mode: rule\nproxy-groups:\n  - name: Manual\n    type: select\n    proxies: [DIRECT, REJECT]\nrules:\n  - MATCH,DIRECT\n")
	cfg := storage.Defaults()
	cfg.Network = platform.CoreOnly
	cfg.Port, _ = available(0)
	r := New(t.TempDir(), assets)
	t.Cleanup(func() { r.Stop() })
	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	defer cancel()
	state, err := r.Start(ctx, p, "", cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	if !state.Preview {
		t.Fatal("missing preview")
	}
	if _, e := available(cfg.Port); e != nil {
		t.Fatal("preview bound mixed port")
	}
	state, err = r.Start(ctx, p, "", cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer target.Close()
	proxyURL := &url.URL{Scheme: "http", Host: net.JoinHostPort("127.0.0.1", fmt.Sprint(cfg.Port))}
	client := http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}, Timeout: 5 * time.Second}
	response, err := client.Get(target.URL)
	if err != nil {
		t.Fatal(err)
	}
	response.Body.Close()
	if response.StatusCode != 204 {
		t.Fatal(response.Status)
	}
	before := r.current.cmd.Process.Pid
	p.Content = []byte("mode: direct\nrules: ['MATCH,DIRECT']\n")
	next, err := r.Start(ctx, p, "", cfg, false)
	if err != nil {
		t.Fatal(err)
	}
	if before != r.current.cmd.Process.Pid || state.Endpoint != next.Endpoint || state.Generation == next.Generation {
		t.Fatal("expected in-place reload")
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, next.Endpoint+"/configs", nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+next.Secret)
	res, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	var active struct{ Mode string }
	err = json.NewDecoder(res.Body).Decode(&active)
	res.Body.Close()
	if err != nil || active.Mode != "direct" {
		t.Fatalf("active mode %q, err %v", active.Mode, err)
	}
	state = next
	conflict, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer conflict.Close()
	occupied := cfg
	occupied.Port = conflict.Addr().(*net.TCPAddr).Port
	if _, err = r.Start(ctx, p, "", occupied, false); err == nil || r.Snapshot().Generation != state.Generation {
		t.Fatal("port collision interrupted the previous instance")
	}
	p.Content = []byte("[not a config]")
	if _, err = r.Start(ctx, p, "", cfg, false); err == nil || r.Snapshot().Generation != state.Generation {
		t.Fatal("bad reload replaced a working core")
	}
	if err = r.Stop(); err != nil {
		t.Fatal(err)
	}
	if _, err = available(cfg.Port); err != nil {
		t.Fatal(err)
	}
}

func TestFileProviderRevision(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires runtime")
	}
	r := New(t.TempDir(), assets)
	t.Cleanup(func() { r.Stop() })
	p := profile.New("本地 Provider")
	p.Content = []byte("proxy-providers:\n  example:\n    type: file\n    path: ./providers/nodes.yaml\nproxy-groups:\n  - name: Manual\n    type: select\n    use: [example]\nrules:\n  - MATCH,DIRECT\n")
	cfg := storage.Defaults()
	cfg.Network = platform.CoreOnly
	cfg.Port, _ = available(0)
	if _, err := r.Verify(t.Context(), p, "", cfg); err == nil {
		t.Fatal("missing file accepted")
	}
	p.Files = map[string][]byte{"providers/nodes.yaml": []byte("proxies:\n  - {name: local-test, type: http, server: 127.0.0.1, port: 34567}\n")}
	st, err := r.Start(t.Context(), p, "", cfg, true)
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, st.Endpoint+"/providers/proxies", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+st.Secret)
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var body bytes.Buffer
	body.ReadFrom(response.Body)
	if response.StatusCode != 200 || !bytes.Contains(body.Bytes(), []byte("local-test")) {
		t.Fatal("provider not active")
	}
	p.Content = bytes.ReplaceAll(p.Content, []byte("./providers/nodes.yaml"), []byte("../outside.yaml"))
	if _, err = r.Start(t.Context(), p, "", cfg, true); err == nil || r.Snapshot().Generation != st.Generation {
		t.Fatal("invalid path replaced the running provider")
	}
}

func TestInspectRoute(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires bundled kernel and compiler")
	}
	r := New(t.TempDir(), assets)
	p := profile.New("rule")
	p.Content = []byte("mode: rule\nsecret: source-secret\nrules: ['MATCH,DIRECT']\n")
	text, err := profile.Route("DOMAIN-SUFFIX", "example.org", "REJECT")
	if err != nil {
		t.Fatal(err)
	}
	p.Overrides = []profile.Override{{Ext: "yaml", Text: text}}
	got, err := r.Inspect(t.Context(), p, "", storage.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(got.Original, "example.org") || !strings.Contains(got.Overridden, "DOMAIN-SUFFIX,example.org,REJECT") || !strings.Contains(got.Final, "mixed-port") || strings.Contains(got.Original+got.Overridden+got.Final, "secret") {
		t.Fatal("incorrect inspection stages")
	}
}

func TestTunRoutingPolicies(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires real Alpha")
	}
	r := New(t.TempDir(), assets)
	p := profile.New("routing")
	p.Content = []byte("mode: rule\nrules: ['MATCH,REJECT']\n")
	cfg := storage.Defaults()
	cfg.Network = platform.Tun
	cfg.Tunnel.IPv6 = true
	cfg.Tunnel.DNS = true
	cfg.Tunnel.MTU = 1380
	compiled, err := r.Verify(t.Context(), p, "", cfg)
	if err != nil || !strings.Contains(compiled, `"ipv6": true`) || !strings.Contains(compiled, `"mtu": 1380`) || !strings.Contains(compiled, `"dns-hijack":`) {
		t.Fatalf("missing dual-stack settings: %s %v", compiled, err)
	}
	for _, mode := range []string{override.AccessOnly, override.AccessExcept} {
		cfg.AccessMode = mode
		for _, list := range []string{"example", "example\n/usr/bin/test-app"} {
			cfg.AccessList = list
			result, err := r.Verify(t.Context(), p, "", cfg)
			if err != nil || !strings.Contains(result, "PROCESS-NAME,example") || !strings.Contains(result, "MATCH,REJECT") {
				t.Fatalf("invalid %s: %v", mode, err)
			}
		}
	}
	cfg.AccessList = "example,REJECT"
	if _, err := r.Verify(t.Context(), p, "", cfg); err == nil {
		t.Fatal("invalid process entry accepted")
	}
	cfg.Network = platform.CoreOnly
	result, err := r.Verify(t.Context(), p, "", cfg)
	if err != nil || strings.Contains(result, "PROCESS-NAME") {
		t.Fatal("rules applied outside TUN")
	}
}

func TestKernelSwitch(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires Alpha and local archives")
	}
	r := New(t.TempDir(), assets)
	defer r.Stop()
	p := profile.New("switch")
	p.Content = []byte("mode: rule\nrules: ['MATCH,DIRECT']\n")
	cfg := storage.Defaults()
	cfg.Network = platform.CoreOnly
	cfg.Port, _ = available(0)
	builds, err := kernel.Catalog()
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{""}
	for _, b := range builds {
		f, err := os.Open(filepath.Join(assets, b.Filename()))
		if os.IsNotExist(err) {
			t.Log("missing optional archive", b.Filename())
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err = b.Install(t.Context(), r.Root, f); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, b.ID)
	}
	for _, id := range append(ids, "") {
		cfg.Kernel = id
		state, err := r.Start(t.Context(), p, "", cfg, false)
		if err != nil || state.Kernel != id || state.Phase != Running {
			t.Fatalf("%s: %v", id, err)
		}
		t.Log(kernel.Label(id))
		cfg.Kernel = "invalid"
		if state, err = r.Start(t.Context(), p, "", cfg, false); err == nil || state.Kernel != id || state.Phase != Running {
			t.Fatal("failed switch lost previous core")
		}
	}
}
