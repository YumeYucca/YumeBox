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
	"github.com/egoist/mygo/ui"
)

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
			visible := ui.NewSignal(true)
			ui.Button("离开").OnClick(func() { visible.Set(false) })
			ui.Show(visible, a.testPage("日志"))
		})
	}, 390, 844)
	defer v.Close()
	awaitPanel(t, v, func() bool { a.monitor.Tick(time.Now()); return v.HasText("recovered") })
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
