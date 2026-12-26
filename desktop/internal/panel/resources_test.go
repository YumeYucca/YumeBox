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
	"testing"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/providers"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestProviderResourceKeepsNameAndActionSpaceAtBothWidths(t *testing.T) {
	st := Style{
		Text: s.Palette.Text, Muted: s.Palette.TextMuted, Danger: s.Palette.Danger,
		Px: func(v float32) float32 { return v }, Tr: func(v string) string { return v },
	}
	updated := time.Date(2026, 1, 3, 4, 5, 6, 0, time.UTC)
	item := ProviderResource(st, model.Provider{
		Kind: providers.Rules, Name: "Example collection with a long name", VehicleType: "file",
		Behavior: "domain", Format: "mrs", RuleCount: 127, UpdatedAt: updated.Format(time.RFC3339Nano),
	})
	const category = "规则集合"
	view := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center)).Children(func() {
			ui.DynamicOn(func() bool { return ui.Current().Size().Get().Width >= 750 }, func(wide bool) {
				ResourceCells(st, item, category, wide)
			})
			ui.Button("宿主操作").Style(s.Width(80), s.NoShrink(true))
		})
	}, 390, 150)
	defer view.Close()
	for _, width := range []float32{390, 1024} {
		view.Resize(width, 150)
		view.Advance(0)
		name, nameOK := view.Find(item.Name)
		action, actionOK := view.Find("宿主操作")
		if !nameOK || !actionOK || name.W <= 0 || name.X+name.W > action.X || action.W < 79 || action.X+action.W > width {
			t.Errorf("width %g: name and action did not fit: %+v and %+v", width, name, action)
		}
		if !view.HasText(category) || !view.HasText("本地文件 · domain · MRS") || !view.HasExactText("127") || !view.HasExactText(updated.Local().Format(time.DateTime)) {
			t.Errorf("width %g: missing category, source, rule details, count or update time: %v", width, view.Texts())
		}
	}
}
