// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"github.com/YumeYucca/YumeBox-Desktop/resources"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	iconPNG, _      = resources.Files.ReadFile("icon.png")
	wallpaperJPG, _ = resources.Files.ReadFile("wallpaper.jpg")
	skyImage, _     = resources.Files.ReadFile("sky.webp")
)

var (
	sky, _       = decodeArt(skyImage)
	icon, _      = ui.DecodeBitmap(iconPNG)
	wallpaper, _ = decodeArt(wallpaperJPG)
	fill         = s.Of(s.Width(s.Fill), s.Height(s.Fill))
	muted        = s.Of(s.FontSize(13), s.TextColor(s.Palette.TextMuted))
	heading      = s.Of(s.FontSize(26), s.FontWeight(s.Bold))
	input        = s.Of(s.Width(s.Fill), s.Height(42), s.Radius(10), s.Padding(0, 12), s.FontSize(14))
	panel        = s.LightDark(s.Hex("#eef5f5"), s.Hex("#242f36"))
	accent       = s.Palette.Accent
)
