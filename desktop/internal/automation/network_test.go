// SPDX-License-Identifier: AGPL-3.0-only
package automation

import (
	"testing"
	"time"
)

func TestStableNetworkAndUserPriority(t *testing.T) {
	var m Monitor
	now := time.Now()
	if m.Observe(now, "home") || m.Observe(now.Add(time.Second), "home") {
		t.Fatal("debounce")
	}
	m.Manual()
	if m.Observe(now.Add(3*time.Second), "home") {
		t.Fatal("overrode manual action")
	}
	if m.Observe(now, "") || !m.Observe(now.Add(2*time.Second), "") || m.Observe(now.Add(4*time.Second), "") {
		t.Fatal("disconnect should fire once")
	}
	p := Policy{Enabled: true, Offline: Stop, Other: Keep, Rules: []Rule{{SSID: "Home ", Action: Start}}}
	if p.Match("home ").Action != Keep || p.Match("Home ").Action != Start || p.Match("").Action != Stop {
		t.Fatal("SSID normalization changed the rule")
	}
}
func TestActiveConnections(t *testing.T) {
	id := "8953f1dd-412a-496a-948d-6f62537dd97a"
	row := "802-11-wireless:activated:" + id
	if got, err := activeID("ethernet:activated:" + id + "\n" + row); err != nil || got != id {
		t.Fatal(got, err)
	}
	for _, raw := range []string{"wifi:activating:" + id, row + "\n" + row, "bad"} {
		if _, err := activeID(raw); err == nil {
			t.Fatal(raw)
		}
	}
	if got, err := activeID("ethernet:activated:" + id); err != nil || got != "" {
		t.Fatal(got, err)
	}
}
