// SPDX-License-Identifier: AGPL-3.0-only

package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func TestMixedMembersAndStableOrder(t *testing.T) {
	var nodes map[string]Node
	raw := "{\"选项\":{\"all\":[\"HK B\",{\"name\":\"HK A\"},\"HK B\",\"JP\",\"\"]}," +
		"\"HK A\":{\"history\":[{\"delay\":10}]},\"JP\":{\"history\":[{\"delay\":2}]}}"
	if err := json.Unmarshal([]byte(raw), &nodes); err != nil {
		t.Fatal(err)
	}
	state := NewSnapshot("rule", nodes)
	for _, tt := range []struct {
		query, order string
		want         []Member
	}{
		{"hk", "按名称", []Member{"HK A", "HK B"}},
		{"", "按延迟", []Member{"JP", "HK A", "HK B"}},
		{"", "原始顺序", []Member{"HK B", "HK A", "JP"}},
	} {
		if got := state.Members("选项", tt.query, tt.order); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.order, got, tt.want)
		}
	}
}

func TestMeasureUniqueAndCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	probe := func(_ context.Context, m Member) int { return len(m) }
	var seen int
	result, err := Measure(ctx, []Member{"A", "A", "", "BB"}, probe, func(n, total int) {
		seen++
		if seen != n || total != 2 {
			t.Errorf("progress %d/%d", n, total)
		}
	})
	if err != nil || seen != 2 || result["A"] != 1 || result["BB"] != 2 {
		t.Fatal(result, err)
	}
	cancel()
	if _, err := Measure(ctx, []Member{"A"}, probe, nil); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
