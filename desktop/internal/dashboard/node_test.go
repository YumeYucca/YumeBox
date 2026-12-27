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
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSurfaceHasNoSeams(t *testing.T) {
	// Contrast the outline against the card so that even half a pixel left
	// uncovered between the corner mask and a straight edge is visible.
	v := ui.NewTester(func() {
		ui.Box().Style(s.Width(161), s.Height(66), s.Radius(16)).
			Material(Surface{Fill: s.Hex("#FFFFFF"), Outline: s.Hex("#000000"), OutlinePx: .75})
	}, 161, 66)
	defer v.Close()
	for _, scale := range []float32{1, 1.25, 1.5, 2, 2.625, 3, 3.25, 4} {
		v.SetScale(scale)
		img := v.Image()
		w, h := img.Rect.Dx(), img.Rect.Dy()
		inset := int(math.Ceil(float64(scale * 20)))
		for y := 3; y < h-3; y++ {
			for x := 3; x < w-3; x++ {
				if (x < inset || x >= w-inset) && (y < inset || y >= h-inset) {
					continue
				}
				if c := img.RGBAAt(x, y); c.R < 252 || c.A < 252 {
					t.Fatalf("seam at %gx, (%d,%d) on %dx%d: %v", scale, x, y, w, h, c)
				}
			}
		}
		if img.RGBAAt(w/2, 0).R > 128 {
			t.Fatalf("missing outline at %gx", scale)
		}
	}
}
