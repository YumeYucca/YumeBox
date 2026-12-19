// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"

	"github.com/egoist/mygo/ui"
)

func click(t *testing.T, window *ui.Tester, label string) {
	t.Helper()
	if err := window.Click(label); err != nil {
		t.Fatalf("%v: %q", err, window.Texts())
	}
}

func waitForRequest(t *testing.T, window *ui.Tester, a *workspace) {
	t.Helper()
	deadline := time.Now().Add(4 * time.Second)
	for a.busy.Peek() && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
		window.Frame()
	}
	if a.busy.Peek() {
		t.Fatal("controller request still pending")
	}
	window.Frame()
}

func TestControllerSession(t *testing.T) {
	const group = "选择/🚀"
	const next = "东京/02"
	var changed atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.Method + " " + r.URL.EscapedPath() {
		case "GET /api/connections":
			json.NewEncoder(w).Encode(map[string]any{"connections": []any{}})
		case "GET /api/configs":
			json.NewEncoder(w).Encode(map[string]string{"mode": "rule"})
		case "GET /api/proxies":
			active := "香港 01"
			if changed.Load() {
				active = next
			}
			json.NewEncoder(w).Encode(map[string]any{"proxies": map[string]any{
				group:    map[string]any{"type": "Selector", "all": []any{"香港 01", map[string]string{"name": next}, next, "DIRECT"}, "now": active},
				"香港 01":  map[string]any{"type": "Trojan", "history": []map[string]int{{"delay": 38}}},
				next:     map[string]any{"type": "Shadowsocks"},
				"DIRECT": map[string]any{"type": "Direct"},
			}})
		case "PUT /api/proxies/" + url.PathEscape(group):
			var body struct{ Name string }
			if json.NewDecoder(r.Body).Decode(&body) != nil || body.Name != next || r.Header.Get("Content-Type") != "application/json" {
				t.Error("incorrect selection payload")
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			changed.Store(true)
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected controller route %q", r.URL.EscapedPath())
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	a, window := dashboard(t, 1180, 760)
	a.address.Set(server.URL + "/api/")
	window.Frame()
	a.attachRemote()
	waitForRequest(t, window, a)
	if a.problem.Peek() == "" || a.data.Peek() != nil {
		t.Fatal("expected authentication failure")
	}
	a.secret.Set("test-key")
	a.attachRemote()
	waitForRequest(t, window, a)
	if a.data.Peek() == nil || len(a.data.Peek().Proxies[group].All) != 3 || !window.HasText("38 ms") {
		t.Fatalf("invalid group after reconnect: %q", window.Texts())
	}
	a.query.Set("东京")
	window.Frame()
	if window.HasText("DIRECT") {
		t.Fatal("filter ignored")
	}
	click(t, window, "切换到 "+next)
	waitForRequest(t, window, a)
	if !changed.Load() || a.data.Peek().Proxies[group].Now != next {
		t.Fatalf("selection not reflected: %q", window.Texts())
	}
	a.detach()
	waitForRequest(t, window, a)
	if a.data.Peek() != nil || a.client != nil || a.secret.Peek() != "" || a.remote.Peek() {
		t.Fatal("session was not cleared")
	}
}

func TestAutomaticGroupIsReadOnly(t *testing.T) {
	a, window := dashboard(t, 940, 760)
	a.remote.Set(true)
	a.client, _ = controller.New(a.address.Peek(), "")
	a.group.Set("auto")
	a.data.Set(&proxy.Snapshot{Mode: "rule", Groups: []string{"auto"}, Proxies: map[string]proxy.Node{"auto": {Type: "URLTest", Now: "A", All: []proxy.Member{"A", "B"}}}})
	a.navigate("代理")
	window.Frame()
	if !window.HasText("B") || window.HasText("切换") {
		t.Fatalf("unexpected actions for automatic group: %q", window.Texts())
	}
}

func TestDisconnectDuringSwitch(t *testing.T) {
	started := make(chan struct{})
	finished := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/proxies/manual" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var body struct{ Name string }
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.Name != "B" {
			t.Error("incorrect selection")
		}
		close(started)
		select {
		case <-r.Context().Done():
			close(finished)
		case <-time.After(3 * time.Second):
			t.Error("switch request was not cancelled")
		}
	}))
	defer server.Close()
	a, window := dashboard(t, 940, 760)
	a.remote.Set(true)
	a.client, _ = controller.New(server.URL, "")
	a.group.Set("manual")
	a.data.Set(&proxy.Snapshot{Mode: "rule", Groups: []string{"manual"}, Proxies: map[string]proxy.Node{
		"manual": {Type: "Selector", Now: "A", All: []proxy.Member{"A", "B"}},
	}})
	a.navigate("代理")
	window.Frame()
	click(t, window, "切换到 B")
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("switch request did not start")
	}
	a.detach()
	waitForRequest(t, window, a)
	select {
	case <-finished:
	case <-time.After(4 * time.Second):
		t.Fatal("pending request still active")
	}
	window.Frame()
	if a.problem.Peek() != "" || a.data.Peek() != nil || a.busy.Peek() || a.remote.Peek() {
		t.Fatalf("cancelled request changed disconnected state: %q", window.Texts())
	}
}
