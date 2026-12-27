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
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo/ui"
)

func connectionTestRecord(id, start, host string, download int64) connection.Record {
	c := connection.Record{ID: id, Start: start, Download: download}
	c.Metadata.Host = host
	return c
}

func connectionTestView(t *testing.T, a *session, width float32) *ui.Tester {
	t.Helper()
	view := ui.NewTester(a.testPage("连接"), width, 768)
	view.Advance(time.Second)
	t.Cleanup(view.Close)
	t.Cleanup(a.cancel)
	return view
}

func connectionTestFind(t *testing.T, view *ui.Tester, label string) ui.Rect {
	t.Helper()
	box, ok := view.Find(label)
	if !ok || box.W <= 0 || box.H <= 0 {
		t.Fatalf("missing or empty %q: %+v", label, box)
	}
	return box
}

func connectionTestAbsent(t *testing.T, view *ui.Tester, label string) {
	t.Helper()
	if _, ok := view.Find(label); ok {
		t.Fatalf("unexpected %q", label)
	}
}

func TestConnectionsPageWidthsSortingAndCurrentDetails(t *testing.T) {
	a := newSession(nil)
	alpha := connectionTestRecord("a", "start-a", "alpha.example", 10)
	alpha.Metadata.Process = strings.Repeat("long process name ", 12)
	alpha.Metadata.DNSMode = "fake-ip"
	beta := connectionTestRecord("b", "start-b", "beta.example", 20)
	a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{alpha, beta}})
	view := connectionTestView(t, a, 390)

	for _, label := range []string{"进程", "主机", "上传", "下载", "alpha.example", "beta.example"} {
		// Matching host labels also identify the full selectable row.
		edge := float32(17)
		if strings.HasSuffix(label, ".example") {
			edge = 9
		}
		if box := connectionTestFind(t, view, label); box.X < edge || box.X+box.W > 390-edge+.5 {
			t.Fatalf("%q exceeds narrow content bounds: %+v", label, box)
		}
	}
	for _, label := range []string{"协议", "代理链路"} {
		connectionTestAbsent(t, view, label)
	}
	if connectionTestFind(t, view, "beta.example").Y >= connectionTestFind(t, view, "alpha.example").Y {
		t.Fatal("initial order is not download descending")
	}
	panelClick(t, view, "下载")
	if connectionTestFind(t, view, "alpha.example").Y >= connectionTestFind(t, view, "beta.example").Y {
		t.Fatal("clicking download did not reverse the sort")
	}

	panelClick(t, view, "alpha.example")
	connectionTestFind(t, view, "fake-ip")
	connectionTestFind(t, view, "搜索主机、进程或代理链")
	alpha.Metadata.DNSMode = "redir-host"
	a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{alpha, beta}})
	view.Advance(150 * time.Millisecond)
	connectionTestFind(t, view, "redir-host")
	connectionTestAbsent(t, view, "fake-ip")

	for _, width := range []float32{1024, 1440} {
		view.Resize(width, 768)
		view.Advance(150 * time.Millisecond)
		connectionTestFind(t, view, "搜索主机、进程或代理链")
		connectionTestFind(t, view, "redir-host")
		inset := max(17, (width-1200)/2+8)
		for _, label := range []string{"进程", "协议", "代理链路", "下载", alpha.Metadata.Process} {
			if box := connectionTestFind(t, view, label); box.X < inset || box.X+box.W > width-inset+.5 {
				t.Fatalf("%q exceeds %.0fpx content bounds: %+v", label, width, box)
			}
		}
	}
	panelClick(t, view, "关闭")
	connectionTestAbsent(t, view, "连接详情")
	panelClick(t, view, "搜索主机、进程或代理链")
	view.Type("not in snapshot")
	view.Advance(150 * time.Millisecond)
	connectionTestFind(t, view, "没有匹配的连接")
}

func TestTableKeyboardSelectionAfterClick(t *testing.T) {
	a := newSession(nil)
	first := connectionTestRecord("a", "one", "first.example", 2)
	first.Metadata.DNSMode = "first-detail"
	second := connectionTestRecord("b", "two", "second.example", 1)
	second.Metadata.DNSMode = "second-detail"
	a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{first, second}})
	v := connectionTestView(t, a, 1024)
	panelClick(t, v, first.Host())
	connectionTestFind(t, v, first.Metadata.DNSMode)
	v.Key(0, ui.KeyDown)
	v.Advance(time.Second)
	connectionTestFind(t, v, second.Metadata.DNSMode)
	v.Key(0, ui.KeyEscape)
	v.Advance(time.Second)
	connectionTestAbsent(t, v, "连接详情")
}

func TestConnectionPollChangesOnlyLiveValues(t *testing.T) {
	a := newSession(nil)
	row := connectionTestRecord("a", "one", "first.example", 2048)
	row.Metadata.Process = "test-browser"
	publish := func() { a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{row}}) }
	publish()
	v := connectionTestView(t, a, 390)
	connectionTestFind(t, v, "2.0 KiB")
	center := connectionTestFind(t, v, row.Host()).Center()
	v.FingerDown(center)
	v.Advance(180 * time.Millisecond)
	row.Download, row.Upload = 4096, 512
	publish()
	v.Advance(50 * time.Millisecond)
	connectionTestFind(t, v, "4.0 KiB")
	connectionTestFind(t, v, "512.0 B")
	connectionTestAbsent(t, v, "2.0 KiB")
	v.FingerUp(center)
	v.Advance(time.Second)
	connectionTestFind(t, v, "连接详情")
	panelClick(t, v, "暂停")
	row.Download = 8192
	row.Metadata.Process = "another-browser"
	publish()
	v.Advance(200 * time.Millisecond)
	connectionTestFind(t, v, "4.0 KiB")
	connectionTestAbsent(t, v, "8.0 KiB")
	panelClick(t, v, "继续")
	connectionTestFind(t, v, "8.0 KiB")
	connectionTestFind(t, v, row.Metadata.Process)
}

func TestCompactConnectionDetailsFollowSelection(t *testing.T) {
	a := newSession(nil)
	row := connectionTestRecord("id", "2026-10-02T05:06:07Z", "node.example", 123456)
	row.Metadata.Process = "browser"
	row.Metadata.ProcessPath = "C:\\Applications\\" + strings.Repeat("very-long-browser-directory\\", 4) + "browser.exe"
	row.Metadata.SourceIP, row.Metadata.SourcePort = "192.0.2.1", "53980"
	row.Metadata.RemoteDestination = "old-target.example.org"
	publish := func() { a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{row}}) }
	publish()
	v := connectionTestView(t, a, 320)
	panelClick(t, v, row.Metadata.Host)
	v.Advance(time.Second)
	path := connectionTestFind(t, v, row.Metadata.ProcessPath)
	remote := connectionTestFind(t, v, row.Metadata.RemoteDestination)
	if path.H < 32 || remote.Y <= path.Y || path.X+path.W > 311 {
		t.Fatalf("narrow details did not wrap and stack: path=%+v remote=%+v", path, remote)
	}
	row.Metadata.RemoteDestination = "new-target.example.org"
	publish()
	v.Advance(time.Second)
	connectionTestFind(t, v, row.Metadata.RemoteDestination)
	connectionTestAbsent(t, v, "old-target.example.org")
	v.Resize(1160, 768)
	v.Advance(time.Second)
	path = connectionTestFind(t, v, row.Metadata.ProcessPath)
	remote = connectionTestFind(t, v, row.Metadata.RemoteDestination)
	if path.X >= 580 || remote.X <= 580 {
		t.Fatalf("wide details lost their columns: path=%+v remote=%+v", path, remote)
	}
}

func TestConnectionsPageGuardsCloseAgainstCurrentSnapshot(t *testing.T) {
	type request struct{ method, path string }
	requests := make(chan request, 1)
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case requests <- request{r.Method, r.URL.EscapedPath()}:
		case <-r.Context().Done():
			return
		}
		select {
		case <-release:
			w.WriteHeader(http.StatusNoContent)
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(release)
	client, err := controller.New(srv.URL, "")
	if err != nil {
		t.Fatal(err)
	}
	a := newSession(client)
	publish := func(records ...connection.Record) { a.metrics.Set(&traffic.Metrics{Connections: records}) }
	original := connectionTestRecord("conn/reused", "old-start", "old.example", 0)
	publish(original)
	view := connectionTestView(t, a, 390)
	assertNoDelete := func(box ui.Rect) {
		t.Helper()
		view.ClickAt(box.Center())
		view.Advance(150 * time.Millisecond)
		// A submitted write sets busy before launching its goroutine. The
		// server holds any response, so no timing guess is needed here.
		if a.monitor.Busy() {
			t.Fatal("guarded click submitted a controller write")
		}
		select {
		case req := <-requests:
			t.Fatalf("guarded click sent %+v", req)
		default:
		}
	}

	panelClick(t, view, "old.example")
	panelClick(t, view, "暂停")
	publish()
	view.Advance(150 * time.Millisecond)
	connectionTestFind(t, view, "old.example")
	assertNoDelete(connectionTestFind(t, view, "打断连接"))

	reused := connectionTestRecord(original.ID, "new-start", "new.example", 0)
	publish(reused)
	view.Advance(150 * time.Millisecond)
	assertNoDelete(connectionTestFind(t, view, "打断连接"))
	panelClick(t, view, "继续")
	connectionTestAbsent(t, view, "连接详情")
	connectionTestFind(t, view, "new.example")

	missingID := connectionTestRecord("", "empty-id-start", "empty-id.example", 0)
	publish(missingID)
	view.Advance(150 * time.Millisecond)
	panelClick(t, view, "empty-id.example")
	assertNoDelete(connectionTestFind(t, view, "打断连接"))

	publish(reused)
	view.Advance(150 * time.Millisecond)
	panelClick(t, view, "new.example")
	a.pollError.Set("连接数据已过期：获取失败")
	view.Advance(150 * time.Millisecond)
	warning := connectionTestFind(t, view, "连接数据已过期：获取失败")
	// The inspector occupies its own pane below the list.
	details := connectionTestFind(t, view, "连接详情")
	if gap := details.Y - warning.Y - warning.H; gap < 0 || gap > 60 {
		t.Fatalf("warning should float at the bottom of the list: %+v, details: %+v", warning, details)
	}
	assertNoDelete(connectionTestFind(t, view, "打断连接"))
	panelClick(t, view, "关闭")
	connectionTestAbsent(t, view, "连接数据已过期：获取失败")
	if a.pollError.Peek() == "" {
		t.Fatal("dismissing the warning marked the snapshot as fresh")
	}
	assertNoDelete(connectionTestFind(t, view, "打断连接"))
	a.pollError.Set("")
	view.Advance(150 * time.Millisecond)

	panelClick(t, view, "打断连接")
	select {
	case req := <-requests:
		if want := (request{http.MethodDelete, "/connections/conn%2Freused"}); req != want {
			t.Fatalf("request = %+v, want %+v", req, want)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("closing the current connection did not send DELETE")
	}
	connectionTestFind(t, view, "new.example")
	publish()
	view.Advance(150 * time.Millisecond)
	connectionTestAbsent(t, view, "连接详情")
	connectionTestFind(t, view, "暂无活动连接")
}

func TestBatchCloseConfirmsAndRechecksFilteredConnections(t *testing.T) {
	requests := make(chan string, 8)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.URL.EscapedPath()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	a := panelTestSession(t, server.URL)
	first := connectionTestRecord("a/1", "start", "match.example", 0)
	second := connectionTestRecord("b", "start", "match.example", 0)
	other := connectionTestRecord("c", "start", "other.example", 0)
	a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{first, second, other}})
	view := connectionTestView(t, a, 1024)
	panelClick(t, view, "关闭全部")
	panelClick(t, view, "取消")
	if a.monitor.Busy() || len(requests) != 0 {
		t.Fatal("cancel submitted a write")
	}
	panelClick(t, view, "关闭全部")
	panelClick(t, view, "确认关闭")
	awaitPanel(t, view, func() bool { return !a.monitor.Busy() })
	if got := proxyPageReceive(t, requests); got != "DELETE /connections" {
		t.Fatal(got)
	}
	panelClick(t, view, "搜索主机、进程或代理链")
	view.Type("match")
	panelClick(t, view, "断开匹配项")
	connectionTestFind(t, view, "断开选中的 2 个连接？")
	second.Start = "reused"
	late := connectionTestRecord("d", "late", "match.example", 0)
	a.metrics.Set(&traffic.Metrics{Connections: []connection.Record{first, second, other, late}})
	view.Frame()
	panelClick(t, view, "确认关闭")
	awaitPanel(t, view, func() bool { return !a.monitor.Busy() })
	if got := proxyPageReceive(t, requests); got != "DELETE /connections/a%2F1" || len(requests) != 0 {
		t.Fatalf("unexpected filtered delete %s, extra=%d", got, len(requests))
	}
}

func TestConnectionsPageKeepsDuplicateClosedRowsDistinct(t *testing.T) {
	a := newSession(nil)
	first := connectionTestRecord("reused", "same-start", "first.example", 3)
	second := connectionTestRecord("reused", "same-start", "second.example", 2)
	second.Metadata.ProcessPath = "/path/second"
	third := connectionTestRecord("reused", "other-start", "third.example", 1)
	a.metrics.Set(&traffic.Metrics{Closed: []connection.Record{first, second, third}})
	view := connectionTestView(t, a, 1024)
	panelClick(t, view, "已关闭")
	for _, label := range []string{"first.example", "second.example", "third.example"} {
		connectionTestFind(t, view, label)
	}
	panelClick(t, view, "second.example")
	connectionTestFind(t, view, "/path/second")
	connectionTestAbsent(t, view, "打断连接")
	panelClick(t, view, "下载")
	connectionTestFind(t, view, "/path/second")
	newer := connectionTestRecord("reused", "same-start", "newest.example", 4)
	a.metrics.Set(&traffic.Metrics{Closed: []connection.Record{newer, first, second, third}})
	view.Advance(150 * time.Millisecond)
	connectionTestFind(t, view, "newest.example")
	connectionTestFind(t, view, "/path/second")
}
