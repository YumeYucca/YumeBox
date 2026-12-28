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
	"encoding/json"
	"slices"
	"strconv"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func TestRuleNumbersAndCaseFoldedSearch(t *testing.T) {
	var rule controller.Rule
	if err := json.Unmarshal([]byte(`{"type":"DOMAIN","payload":"東京.ÄBC","proxy":"Select","extra":{"hitCount":9007199254740993,"missCount":2}}`), &rule); err != nil {
		t.Fatal(err)
	}
	rows := RuleRows([]controller.Rule{rule, {Type: "MATCH", Proxy: "DIRECT"}})
	if rows[0].Value(RuleHits) != "9007199254740993 / 2" || rows[1].Value(RuleHits) != "" {
		t.Fatal("missing or rounded hit counts")
	}
	if got := FilterRules(rows, " domain 東京.äbc seL ", RuleOrder{}); len(got) != 1 || got[0] != rows[0] {
		t.Fatal("search changed across field boundaries")
	}
}

func BenchmarkRuleTable(b *testing.B) {
	var base controller.Rule
	if err := json.Unmarshal([]byte(`{"type":"DomainSuffix","proxy":"DIRECT","extra":{"hitCount":12345,"missCount":678}}`), &base); err != nil {
		b.Fatal(err)
	}
	rules := make([]controller.Rule, 5000)
	for i := range rules {
		rules[i] = base
		rules[i].Payload = "Site-" + strconv.Itoa(i) + ".example.org"
	}
	b.Run("build", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			RuleRows(rules)
		}
	})
	rows := RuleRows(rules)
	b.Run("search", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			FilterRules(rows, "Suffix site-3", RuleOrder{})
		}
	})
}

func TestFilterRulesRetainsOriginalIdentity(t *testing.T) {
	indices := [...]int{0, 1, 2, 3}
	original := []controller.Rule{
		{Index: &indices[0], Type: "DOMAIN", Payload: "z.example", Proxy: "DIRECT", Size: 12},
		{Index: &indices[1], Type: "DOMAIN", Payload: "b.example", Proxy: "DIRECT", Size: 2},
		{Index: &indices[2], Type: "DOMAIN", Payload: "a.example", Proxy: "DIRECT", Size: 2},
		{Index: &indices[3], Type: "MATCH", Proxy: "REJECT"},
	}
	all := RuleRows(original)
	if same := FilterRules(all, "  ", RuleOrder{}); &same[0] != &all[0] {
		t.Fatal("original ordering without a filter copied the snapshot")
	}
	filtered := FilterRules(all, " direct ", RuleOrder{Column: RuleCount})
	want := []*RuleRow{all[1], all[2], all[0]}
	if !slices.Equal(filtered, want) {
		t.Fatalf("expected a stable numeric sort of the matching rows, got %v", filtered)
	}
	for i, row := range all {
		if row.Rule != &original[i] || *row.Rule.Index != i || row.Number != i+1 {
			t.Fatalf("row %d lost its original position after sorting: %+v", i, row)
		}
	}
	if row := all[3]; row.Content != "MATCH" || row.Value(RuleCount) != "" {
		t.Fatalf("missing payload or count rendered incorrectly: %+v", row)
	}
}

func TestFilterRulesKeepsPriorViewsAndSignals(t *testing.T) {
	rules := make([]controller.Rule, 130)
	for i := range rules {
		rules[i] = controller.Rule{Type: "DOMAIN", Payload: "K.example", Proxy: "DIRECT"}
	}
	all := RuleRows(rules)
	signal := all[64].EnabledSignal()
	signal.Set(false)
	prior := FilterRules(all, "domain k.example direct", RuleOrder{Column: RuleTarget, Desc: true})
	reordered := FilterRules(all, "k.example", RuleOrder{Column: RuleNumber, Desc: true})
	if !slices.Equal(prior, all) || len(reordered) != len(all) {
		t.Fatal("filtering changed a prior view, lost rows, or reordered equal keys")
	}
	for i, row := range reordered {
		if row != all[len(all)-1-i] {
			t.Fatalf("sorted row %d lost its original identity", i)
		}
	}
	if reordered[len(all)-1-64].EnabledSignal().Get() {
		t.Fatal("sorting lost the rule's live switch state")
	}
}

func TestRuleSetRowsKeepZeroCountAndSearchableSource(t *testing.T) {
	style := Style{Tr: func(key string) string {
		if key == "本地文件" {
			return "Local file"
		}
		return key
	}}
	all := RuleSetRows(style, []model.Provider{
		{Name: "LAN", VehicleType: "FiLe", Behavior: "ipcidr"},
		{Name: "Blocklist", VehicleType: "HTTP", Behavior: "domain", RuleCount: 4},
	})
	local := FilterRules(all, "local file", RuleOrder{})
	if len(local) != 1 || local[0].Content != "LAN" || local[0].Value(RuleCount) != "0" {
		t.Fatalf("missing empty local provider or its source: %v", local)
	}
}
