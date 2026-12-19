// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"context"
	"fmt"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"net/http"
	"net/http/httptest"
	"os"
	"sync/atomic"
	"testing"
)

func TestPrefetch(t *testing.T) {
	assets := os.Getenv("YUME_TEST_ASSETS")
	if assets == "" {
		t.Skip("requires real compiler")
	}
	var downloads atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			w.WriteHeader(503)
			return
		}
		if r.Header.Get("X-Provider") != "demo" {
			t.Error("provider header lost")
		}
		downloads.Add(1)
		fmt.Fprintln(w, "proxies: [{name: test, type: http, server: 127.0.0.1, port: 8088}]")
	}))
	defer server.Close()
	p := profile.New("prefetch")
	p.Content = []byte(fmt.Sprintf("proxy-providers:\n  sample:\n    type: http\n    url: %s/nodes\n    header: {X-Provider: [demo]}\n  fail:\n    type: http\n    url: %s/bad\nproxy-groups: [{name: demo, type: select, use: [sample]}]\nrules: ['MATCH,DIRECT']\n", server.URL, server.URL))
	r := New(t.TempDir(), assets)
	progress := 0
	report, err := r.Prefetch(t.Context(), p, false, func(i, total int) {
		progress = i
		if total != 2 {
			t.Error(total)
		}
	})
	if err != nil || report.Attempted != 2 || report.Failed != 1 || progress != 2 {
		t.Fatal(report, err)
	}
	report, err = r.Prefetch(t.Context(), p, false, nil)
	if err != nil || report.Cached != 1 || report.Failed != 1 || downloads.Load() != 1 {
		t.Fatal(report, err)
	}
	if _, err := r.Verify(t.Context(), p, "", storage.Defaults()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := r.Prefetch(ctx, p, false, nil); err == nil {
		t.Fatal("ignored cancellation")
	}
}
