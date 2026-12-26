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

package pages

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/panel"
	"github.com/egoist/mygo/ui"
)

func TestPausedLogList(t *testing.T) {
	var b panel.LogBuffer
	add := func(msg string) { b.Add(model.LogEntry{Level: "info", Message: msg}) }
	add("before")
	v := ui.NewTester(func() { ui.Column().Style(body).Children(func() { logList(&b) }) }, 390, 844)
	defer v.Close()
	click := func(label string) {
		t.Helper()
		if err := v.Click(label); err != nil {
			t.Fatal(err)
		}
	}
	visible := func(label string, want bool) {
		t.Helper()
		if _, ok := v.Find(label); ok != want {
			t.Fatalf("%q visible=%t, texts: %v", label, ok, v.Texts())
		}
	}
	click("暂停")
	add("during")
	v.Advance(2 * time.Second)
	visible("before", true)
	visible("during", false)
	click("恢复")
	visible("during", true)
	click("暂停")
	add("pending")
	click("清空")
	v.Advance(time.Second)
	visible("暂无内核日志", true)
	visible("pending", false)
	visible("暂停", true)
	add("<strong>plain</strong>")
	v.Advance(time.Second)
	visible("<strong>plain</strong>", true)
}

func TestLogStreamRetryAndUnmount(t *testing.T) {
	var requests, redirects atomic.Int32
	closed := make(chan struct{}, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/logs" {
			redirects.Add(1)
			http.Error(w, "unexpected", 500)
			return
		}
		if r.Header.Get("Authorization") != "Bearer test" || r.URL.Query().Get("level") != "debug" {
			http.Error(w, "unexpected", 401)
			return
		}
		if requests.Add(1) == 1 {
			http.Redirect(w, r, "/redirected", 302)
			return
		}
		fmt.Fprintln(w, `{"type":"info","payload":"recovered"}`)
		w.(http.Flusher).Flush()
		<-r.Context().Done()
		closed <- struct{}{}
	}))
	defer server.Close()
	client, err := controller.New(server.URL, "test")
	if err != nil {
		t.Fatal(err)
	}
	a := newSession(client)
	defer a.cancel()
	v := ui.NewTester(func() {
		ui.Column().Style(body).Children(func() {
			ui.Button("离开").OnClick(func() { a.active.Set(proxyTab) })
			ui.Show(func() bool { return a.active.Get() == homeTab }, a.logsPage)
		})
	}, 390, 844)
	defer v.Close()
	awaitPanelText(t, v, "重试")
	if err := v.Click("重试"); err != nil {
		t.Fatal(err)
	}
	awaitPanelText(t, v, "recovered")
	if err := v.Click("离开"); err != nil {
		t.Fatal(err)
	}
	select {
	case <-closed:
	case <-time.After(3 * time.Second):
		t.Fatal("stream survived unmount")
	}
	if redirects.Load() != 0 || requests.Load() != 2 {
		t.Errorf("requests=%d redirected=%d", requests.Load(), redirects.Load())
	}
}
