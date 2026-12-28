// SPDX-License-Identifier: AGPL-3.0-or-later
package pages

import (
	"strings"
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/egoist/mygo/ui"
)

func TestRouterOverrides(t *testing.T) {
	var r *routerView
	var raw string
	host := &Router{Call: func(action string, d Settings, done func(*RouterStatus, bool)) {
		switch action {
		case "override_builtin":
			done(&RouterStatus{Settings: Settings{Content: "mode: direct"}}, false)
		case "override_library":
			if raw != "" && raw != d.PreviousOverride {
				t.Fatal("stale snapshot")
			}
			raw = d.Content
			done(&RouterStatus{Writable: true, OverrideData: raw}, false)
		default:
			t.Fatal(action)
		}
	}}
	tr := func(s string) string { return s }
	v := ui.NewTester(func() {
		r = newRouter(host, tr, func(string, bool) {})
		r.state.Set(RouterStatus{Writable: true})
		pal := dashboard.Colors(false)
		r.overrideCards(pal, tr)
		r.dialogs(pal)
	}, 1024, 768)
	defer v.Close()
	panelClick(t, v, "添加直连规则")
	if d := r.editor.Peek(); d == nil || !d.doc.ReadOnly {
		t.Fatal("builtin must be read-only")
	}
	r.editor.Set(nil)
	v.Advance(time.Second)
	r.receiveOverrides("override_import", Settings{}, `[{"name":"one.yaml","content":"port: 8080"},{"name":"two.js","content":"function main(p){return p}"}]`)
	awaitPanel(t, v, func() bool { return r.editor.Peek() != nil })
	if r.editor.Peek().name.Peek() != "one.yaml" || len(r.overrideLibrary.Peek().Files) != 2 {
		t.Fatal("import did not open first file")
	}
	r.editor.Set(nil)
	v.Advance(time.Second)
	r.profiles(dashboard.Colors(false), tr).EditOverrides(model.Profile{ID: "legacy", Name: "sample"})
	v.Advance(time.Second)
	awaitPanelText(t, v, "配置覆写")
	panelClick(t, v, "防止 DNS 泄露")
	panelClick(t, v, "保存")
	if !strings.Contains(raw, "builtin-prevent-dns-leak") {
		t.Fatalf("not bound: %s", raw)
	}
}
