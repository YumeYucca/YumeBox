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

package ui

import (
	"strconv"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/egoist/mygo/ui"
)

func TestProxyExpansionMountsCardsAsRowsAppear(t *testing.T) {
	a := &workspace{
		session: newSession("", ""), cfg: NewSignal(model.Settings{}),
		layout: NewSignal("卡片"), order: NewSignal("原始顺序"), search: NewSignal(""),
		browser: &browserHost{hideTimeout: NewSignal(false)},
	}
	a.latencyTests = newProxyTests(t.Context())
	members := make([]proxy.Member, 600)
	for i := range members {
		members[i] = proxy.Member("JP " + strconv.Itoa(i))
	}
	a.data.Set(proxy.NewSnapshot("rule", map[string]proxy.Node{"Group": {Type: "Selector", All: members}}))
	v := ui.NewTester(func() { a.proxies(paletteFor()) }, 390, 750)
	defer v.Close()
	if len(a.latencyTests.readings) != 2 {
		t.Fatalf("mounted %d cards while folded", len(a.latencyTests.readings))
	}
	if err := v.Click("Group"); err != nil {
		t.Fatal(err)
	}
	first := len(a.latencyTests.readings)
	v.Advance(time.Second)
	visible := len(a.latencyTests.readings)
	if first >= visible || visible > 40 || !v.HasExactText("JP 4") {
		t.Fatalf("cards at start=%d, after expansion=%d", first, visible)
	}
	if err := v.Click("Group"); err != nil {
		t.Fatal(err)
	}
	v.Advance(time.Second)
	if v.HasExactText("JP 4") {
		t.Fatal("collapsed cards stayed mounted")
	}
}

func TestProxyPageWithFixedAndExpandableGroups(t *testing.T) {
	a := &workspace{
		session: newSession("", ""), cfg: NewSignal(model.Settings{}),
		layout: NewSignal("列表"), order: NewSignal("原始顺序"), search: NewSignal(""),
	}
	a.latencyTests = &proxyTests{
		running: ui.NewSet[proxy.Member](), sources: ui.NewSet[probeSource](),
		readings: make(map[proxy.Member]*Signal[*proxy.Measurement]),
	}
	a.data.Set(&proxy.Snapshot{
		Groups: []string{"Small", "Large"},
		Proxies: map[string]proxy.Node{
			"Small": {Type: "Selector", All: []proxy.Member{"First", "Second"}},
			"Large": {Type: "Selector", All: []proxy.Member{"Alpha", "Beta", "Gamma"}},
		},
	})
	view := ui.NewTester(func() { a.proxies(paletteFor()) }, 800, 400)
	defer view.Close()
	for _, label := range []string{"Small", "First", "Second", "Large"} {
		if _, ok := view.Find(label); !ok {
			t.Fatalf("missing %q on opening proxy page", label)
		}
	}
	if _, ok := view.Find("Gamma"); ok {
		t.Fatal("third node shown before expanding the group")
	}
	if err := view.Click("Large"); err != nil {
		t.Fatal(err)
	}
	view.Advance(time.Second)
	if box, ok := view.Find("Gamma"); !ok || box.H <= 0 || box.Y < 0 || box.Y+box.H > 400 {
		t.Fatalf("third node not in view after expansion: %+v", box)
	}
}
