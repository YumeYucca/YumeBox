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

package dashboard

import (
	"slices"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHomeToolbarWideAction(t *testing.T) {
	// At 320 DIP the Japanese power label reserves 114 of the 210 available
	// on Linux. The mode picker must stay usable, not just the power button.
	var selected string
	v := ui.NewTester(func() {
		tabs := Tabs{Tr: func(key string) string { return key }}
		snap := &proxy.Snapshot{Mode: "rule"}
		ui.Row().Style(s.Width(210), s.Height(ToolbarHeight)).Children(func() {
			tabs.HomeToolbar(Colors(false), func() *proxy.Snapshot { return snap }, func() bool { return false },
				func(mode string) { selected = mode }, func() {
					ui.ButtonBase().Label("起動中").Style(s.Width(114), s.Height(ToolbarHeight))
				})
		})
	}, 320, 800)
	defer v.Close()
	v.Frame()
	if err := v.Click("全局"); err != nil || selected != "global" {
		t.Fatalf("mode selection: %q, %v", selected, err)
	}
	modes, ok := v.Find("运行模式")
	power, found := v.Find("起動中")
	if !ok || !found || modes.X+modes.W > power.X || power.X+power.W > 210 {
		t.Fatalf("modes %+v, power %+v", modes, power)
	}
}

func TestHomeRouteAndArtwork(t *testing.T) {
	if got := CurrentRoute(nil, "missing"); got != (Route{}) {
		t.Fatal(got)
	}
	snap := proxy.NewSnapshot("rule", map[string]proxy.Node{
		"GLOBAL": {All: []proxy.Member{"Proxy", "DIRECT"}, Now: "DIRECT"},
		"Proxy":  {Type: "Selector", All: []proxy.Member{"香港"}, Now: "香港"},
		"香港":     {All: []proxy.Member{"香港 03"}, Now: "香港 03"},
		"香港 03":  {Type: "Shadowsocks"},
	})
	route := CurrentRoute(snap, snap.PreferredGroup(""))
	if route.Node != "香港 03" || homeRegion(route.Node) != "hk" {
		t.Fatal(route)
	}
	if got := homePolicyPath(snap, route); !slices.Equal(got, []string{"Proxy", "香港"}) {
		t.Fatal(got)
	}
	snap.Mode = "GLOBAL"
	if got := CurrentRoute(snap, "Proxy"); got.Group != "GLOBAL" || got.Node != "DIRECT" {
		t.Fatal(got)
	}
	snap.Mode = "direct"
	if got := CurrentRoute(snap, "Proxy"); got.Node != "DIRECT" || len(homePolicyPath(snap, got)) != 0 {
		t.Fatal(got)
	}
	snap.Mode = "rule"
	snap.Proxies["香港"] = proxy.Node{All: []proxy.Member{"Proxy"}, Now: "Proxy"}
	if got := CurrentRoute(snap, "Proxy"); CanProbeNode(got.Node) || len(homePolicyPath(snap, got)) != 2 {
		t.Fatal(got)
	}
}
