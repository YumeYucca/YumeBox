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

package panel

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProxyPanelMembers(t *testing.T) {
	original := []proxy.Member{"Zulu", "beta", "Alpha"}
	state := &proxy.Snapshot{Proxies: map[string]proxy.Node{
		"Region": {All: original},
		"Alpha":  {History: []struct{ Delay int }{{10}}},
		"Zulu":   {History: []struct{ Delay int }{{20}}},
	}}
	for _, tt := range []struct {
		term, order string
		want        []proxy.Member
	}{
		{"REGION", "按名称", []proxy.Member{"Alpha", "Zulu", "beta"}},
		{"region", "按延迟", []proxy.Member{"Alpha", "Zulu", "beta"}},
		{"ALP", "原始顺序", []proxy.Member{"Alpha"}},
		{"", "原始顺序", []proxy.Member{"Zulu", "beta", "Alpha"}},
	} {
		if got := Members(state, "Region", tt.term, tt.order); !slices.Equal(got, tt.want) {
			t.Fatalf("Members(%q, %q) = %v, want %v", tt.term, tt.order, got, tt.want)
		}
	}
}

var proxyPanelTestStyle = Style{
	Text: s.Palette.Text, Muted: s.Palette.TextMuted, Success: s.Palette.Success,
	Px: func(v float32) float32 { return v }, Tr: func(v string) string { return v },
}

func TestProxyPanelCardActivation(t *testing.T) {
	for _, list := range []bool{true, false} {
		t.Run(fmt.Sprintf("list=%v", list), func(t *testing.T) {
			state := ui.NewSignal(&proxy.Snapshot{Proxies: map[string]proxy.Node{
				"Select": {Type: "sElEcToR", Now: "one"},
				"Auto":   {Type: "URLTest", Now: "first"},
			}})
			var chosen [][2]string
			var probes []string
			view := ui.NewTester(func() {
				for _, pair := range [...]struct{ group, node string }{{"Select", "one"}, {"Select", "two"}, {"Auto", "auto node"}} {
					ui.Box().Style(s.Width(s.Fill), s.Height(60)).Children(func() {
						NodeCard(proxyPanelTestStyle, state, pair.group, proxy.Member(pair.node), list, pair.node, func() string { return "type" }, nil, func() ui.Element {
							return ui.Button("test " + pair.node).OnClick(func() { probes = append(probes, pair.node) })
						}, func(group, node string) { chosen = append(chosen, [2]string{group, node}) })
					})
				}
			}, 390, 260)
			defer view.Close()
			for _, label := range []string{"one", "auto node", "test two", "test auto node"} {
				if err := view.Click(label); err != nil {
					t.Fatal(err)
				}
			}
			if len(chosen) != 0 || !slices.Equal(probes, []string{"two", "auto node"}) {
				t.Fatalf("active/automatic card or chip selected a node: selections=%v probes=%v", chosen, probes)
			}
			if err := view.Focus("two"); err != nil {
				t.Fatal(err)
			}
			view.Key(0, ui.KeyEnter)
			if !slices.Equal(chosen, [][2]string{{"Select", "two"}}) {
				t.Fatalf("keyboard selection = %v", chosen)
			}
		})
	}
}

func TestProxyPanelTrafficDirections(t *testing.T) {
	m := ui.NewSignal(&traffic.Metrics{Rate: traffic.Rate{Down: 1024, Up: 2048}, DownloadTotal: 3072, UploadTotal: 4096})
	view := ui.NewTester(func() {
		TrafficReading(proxyPanelTestStyle, m, true, s.FontSize(16), nil, true)
		TrafficReading(proxyPanelTestStyle, m, false, s.FontSize(16), nil, true)
	}, 390, 200)
	defer view.Close()
	for _, label := range []string{"1.0 KiB/s", "2.0 KiB/s", "累计下载  3.0 KiB", "累计上传  4.0 KiB"} {
		if _, ok := view.Find(label); !ok {
			t.Fatalf("missing initial readout %q", label)
		}
	}
	m.Set(&traffic.Metrics{Rate: traffic.Rate{Down: 5120, Up: 1024}, DownloadTotal: 8192, UploadTotal: 6144})
	view.Advance(time.Second)
	for _, label := range []string{"5.0 KiB/s", "1.0 KiB/s", "累计下载  8.0 KiB", "累计上传  6.0 KiB"} {
		if _, ok := view.Find(label); !ok {
			t.Fatalf("missing updated readout %q", label)
		}
	}
}
