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
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBrowserTableDragDoesNotOpenInspector(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"rules":[`)
		for i := 0; i < 80; i++ {
			if i != 0 {
				fmt.Fprint(w, ",")
			}
			fmt.Fprintf(w, `{"index":%d,"type":"DOMAIN","payload":"row-%02d","proxy":"DIRECT"}`, i, i)
		}
		fmt.Fprint(w, `]}`)
	}))
	defer server.Close()
	for _, page := range []string{"连接", "规则"} {
		t.Run(page, func(t *testing.T) {
			a := panelTestSession(t, server.URL)
			items := make([]connection.Record, 80)
			for i := range items {
				id := fmt.Sprintf("row-%02d", i)
				items[i] = connectionTestRecord(id, "start", id, 0)
			}
			a.metrics.Set(&traffic.Metrics{Connections: items})
			v := ui.NewTester(a.testPage(page), 369, 640)
			defer v.Close()
			awaitPanelText(t, v, "row-08")
			v.Advance(time.Second)
			before, _ := v.Find("row-08")
			start := before.Center()
			v.FingerDown(start)
			v.Advance(160 * time.Millisecond)
			v.FingerMove(ui.Point{X: start.X, Y: start.Y - 18})
			end := ui.Point{X: start.X, Y: start.Y - 100}
			v.FingerMove(end)
			v.Advance(180 * time.Millisecond)
			v.FingerUp(end)
			v.Advance(time.Second)
			if _, shown := v.Find(page + "详情"); shown {
				t.Fatalf("pan opened %s details", page)
			}
			after, ok := v.Find("row-08")
			if !ok || after.Y >= before.Y {
				t.Fatalf("pan did not move row: %+v -> %+v", before, after)
			}
			v.FingerDown(after.Center())
			v.FingerCancel()
			v.Advance(250 * time.Millisecond)
			if _, shown := v.Find(page + "详情"); shown {
				t.Fatal("canceled finger selected a row")
			}
			v.FingerDown(after.Center())
			v.FingerUp(after.Center())
			v.Advance(time.Second)
			if _, shown := v.Find(page + "详情"); !shown {
				t.Fatal("tap did not select a row")
			}
		})
	}
}

func scrollFixture(t *testing.T) *ui.Tester {
	t.Helper()
	v := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			scrollPage(func() {
				ui.Text("top").Style(s.Height(28), s.NoShrink(true))
				ui.Box().Style(s.Height(720), s.NoShrink(true))
				ui.Text("bottom").Style(s.Height(28), s.NoShrink(true))
			})
		})
	}, 360, 400)
	t.Cleanup(v.Close)
	return v
}

func markerY(t *testing.T, v *ui.Tester, label string) float32 {
	t.Helper()
	box, ok := v.Find(label)
	if !ok {
		t.Fatalf("missing %s", label)
	}
	return box.Y
}

func TestPageScrollWheelEdges(t *testing.T) {
	v := scrollFixture(t)
	p := ui.Point{X: 160, Y: 180}
	top := markerY(t, v, "top")
	v.SendScroll(p, ui.ScrollEvent{DY: -120})
	v.Advance(75 * time.Millisecond)
	if d := markerY(t, v, "top") - top; d <= 0 || d > 50 {
		t.Fatalf("top wheel displacement = %v", d)
	}
	v.Advance(time.Second)
	if markerY(t, v, "top") != top {
		t.Fatal("wheel never settled")
	}
	v.Scroll(p, 0, 2000)
	v.Advance(time.Second)
	bottom := markerY(t, v, "bottom")
	v.Scroll(p, 0, 72)
	if markerY(t, v, "bottom") >= bottom {
		t.Fatal("bottom did not yield")
	}
	v.Advance(time.Second)
	if markerY(t, v, "bottom") != bottom {
		t.Fatal("bottom never settled")
	}
}

func TestPageTouchPullAndRelease(t *testing.T) {
	v := scrollFixture(t)
	top := markerY(t, v, "top")
	start := ui.Point{X: 120, Y: 80}
	end := ui.Point{X: 120, Y: 195}
	dragFinger(v, start, ui.Point{X: 120, Y: 92}, ui.Point{X: 120, Y: 130}, end)
	d := markerY(t, v, "top") - top
	if d <= 0 || d > 50 {
		t.Fatalf("finger pull displacement = %v", d)
	}
	v.Advance(300 * time.Millisecond)
	if markerY(t, v, "top") != top+d {
		t.Fatal("spring released under held finger")
	}
	v.Touch(1, ui.TouchEnded, end)
	v.FingerUp(end)
	v.Advance(time.Second)
	if markerY(t, v, "top") != top {
		t.Fatal("finger release did not settle at the edge")
	}
}

// Browser events report both the contact and MyGo's primary pointer pan.
func dragFinger(v *ui.Tester, points ...ui.Point) {
	v.Touch(1, ui.TouchBegan, points[0])
	v.FingerDown(points[0])
	for _, p := range points[1:] {
		v.Touch(1, ui.TouchMoved, p)
		v.FingerMove(p)
	}
}

func TestPageTouchBottomAndCancel(t *testing.T) {
	v := scrollFixture(t)
	p := ui.Point{X: 150, Y: 230}
	v.Scroll(p, 0, 2000)
	v.Advance(time.Second)
	bottom := markerY(t, v, "bottom")
	end := ui.Point{X: 150, Y: 140}
	dragFinger(v, p, ui.Point{X: 150, Y: 212}, end)
	if d := bottom - markerY(t, v, "bottom"); d <= 0 || d > 50 {
		t.Fatalf("bottom pull displacement = %v", d)
	}
	v.Touch(1, ui.TouchCanceled, end)
	v.FingerCancel()
	v.Advance(time.Second)
	if markerY(t, v, "bottom") != bottom {
		t.Fatal("canceled drag did not settle")
	}
}

func TestPageTouchFlingIntoEdge(t *testing.T) {
	v := scrollFixture(t)
	p := ui.Point{X: 120, Y: 270}
	v.Scroll(p, 0, 2000)
	v.Advance(time.Second)
	bottom := markerY(t, v, "bottom")
	v.Scroll(p, 0, -100)
	end := ui.Point{X: 120, Y: 200}
	dragFinger(v, p, ui.Point{X: 120, Y: 260}, end)
	if d := markerY(t, v, "bottom") - bottom; d < 39 || d > 41 {
		t.Fatalf("native pan should leave 40 DIPs to the edge, got %v", d)
	}
	v.Touch(1, ui.TouchEnded, end)
	v.FingerUp(end)
	v.Advance(100 * time.Millisecond)
	if markerY(t, v, "bottom") >= bottom {
		t.Fatal("fling stopped abruptly at the bottom")
	}
	v.Advance(time.Second)
	if markerY(t, v, "bottom") != bottom {
		t.Fatal("fling did not settle")
	}
}

func TestProxyTouchReversesIntoList(t *testing.T) {
	a := newSession(nil)
	defer a.cancel()
	a.data.Set(proxyPageSnapshot("old"))
	v := proxyPageView(a.testPage("代理"))
	defer v.Close()
	v.Resize(390, 280)
	v.Advance(time.Second)
	group, ok := v.Find("Choice")
	if !ok {
		t.Fatal(v.Texts())
	}
	start := group.Center()
	dragFinger(v, start, ui.Point{X: start.X, Y: start.Y + 12}, ui.Point{X: start.X, Y: start.Y + 60})
	if markerY(t, v, "Choice") <= group.Y {
		t.Fatal("virtual proxy list did not pull")
	}
	back := ui.Point{X: start.X, Y: start.Y + 36}
	v.Touch(1, ui.TouchMoved, back)
	v.FingerMove(back)
	v.Advance(time.Second)
	if markerY(t, v, "Choice") >= group.Y {
		t.Fatal("reversing the gesture did not resume normal scrolling")
	}
	v.Touch(1, ui.TouchEnded, back)
	v.FingerUp(back)
}

func TestPageScrollIgnoresHorizontalAndReducedMotion(t *testing.T) {
	v := scrollFixture(t)
	p := ui.Point{X: 120, Y: 80}
	top := markerY(t, v, "top")
	dragFinger(v, p, ui.Point{X: 170, Y: 90}, ui.Point{X: 240, Y: 130})
	if markerY(t, v, "top") != top {
		t.Fatal("horizontal drag moved the page")
	}
	v.Touch(1, ui.TouchCanceled, p)
	v.FingerCancel()
	v.SetReduceMotion(true)
	v.Scroll(p, 0, -120)
	dragFinger(v, p, ui.Point{X: 120, Y: 110}, ui.Point{X: 120, Y: 180})
	if markerY(t, v, "top") != top {
		t.Fatal("page moved past the edge with reduced motion")
	}
}
