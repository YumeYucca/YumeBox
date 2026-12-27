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
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type processIconRequest struct {
	path string
	icon *Signal[*ui.Bitmap]
}

// Only visible processes request icons. Keep pending and failed lookups in
// the same bounded cache so polling never retries them on every connection.
type processIconCache struct {
	icons map[string]*Signal[*ui.Bitmap]
	paths [128]string
	next  int
	queue chan processIconRequest
}

func (a *workspace) processIcon(path string) *Signal[*ui.Bitmap] {
	// A remote process path is display data, never a local shell item.
	if a.remote.Peek() || !filepath.IsAbs(path) || strings.ContainsRune(path, 0) {
		return nil
	}
	switch runtime.GOOS {
	case "windows":
		if len(filepath.VolumeName(path)) != 2 { // exclude UNC and device paths
			return nil
		}
	case "darwin":
		if i := strings.Index(path, ".app/"); i >= 0 {
			path = path[:i+len(".app")]
		}
	}
	cache := &a.processIcons
	if icon := cache.icons[path]; icon != nil {
		return icon
	}
	if cache.icons == nil {
		cache.icons = make(map[string]*Signal[*ui.Bitmap])
		cache.queue = make(chan processIconRequest, len(cache.paths))
		a.workers.Go(a.loadProcessIcons)
	}
	icon := NewSignal[*ui.Bitmap](nil)
	select {
	case cache.queue <- processIconRequest{path, icon}:
		delete(cache.icons, cache.paths[cache.next])
		cache.paths[cache.next] = path
		cache.next = (cache.next + 1) % len(cache.paths)
		cache.icons[path] = icon
		return icon
	default:
		return nil
	}
}

func (a *workspace) loadProcessIcons() {
	for {
		select {
		case <-a.background.Done():
			return
		case req := <-a.processIcons.queue:
			data, err := mygo.Shell.FileIcon(req.path, 64)
			if err != nil {
				continue
			}
			if bitmap, err := ui.DecodeBitmap(data); err == nil {
				a.update(func() { req.icon.Set(bitmap) })
			}
		}
	}
}

func (a *workspace) processGlyph(pal *palette, path string, size float32) {
	icon := a.processIcon(path)
	style := s.Of(s.Width(size), s.Height(size), s.NoShrink(true), s.TextColor(pal.textMuted))
	if icon == nil {
		// Remote paths never acquire an OS icon. Keep the placeholder in
		// the same glyph atlas as the rest of the row.
		ui.Icon(symbols["cpu"]).Style(style)
		return
	}
	ui.Image(func() ui.ImageSource {
		if bitmap := icon.Get(); bitmap != nil {
			return bitmap
		}
		return symbols["cpu"]
	}).Style(style)
}
