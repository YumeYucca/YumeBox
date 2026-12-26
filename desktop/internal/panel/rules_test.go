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
	"slices"
	"testing"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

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
