// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"os"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/platform"
)

type wallpaperStamp struct {
	path     string
	modified time.Time
	size     int64
}
type wallpaperWatch struct {
	checking bool
	next     time.Time
	stamp    wallpaperStamp
}

// KDE and GNOME can change the file or just replace it in place. Retain the
// last decoded bitmap if the desktop is in the middle of switching pictures.
func (a *workspace) followWallpaper(now time.Time) {
	watch := &a.wallWatch
	if watch.checking {
		return
	}
	cfg := a.cfg.Peek()
	if cfg.Source != "system" {
		*watch = wallpaperWatch{}
		return
	}
	if now.Before(watch.next) {
		return
	}
	watch.next = now.Add(10 * time.Second)
	watch.checking = true
	old := watch.stamp
	previous := a.picture.Peek()
	a.workers.Add(1)
	go func() {
		defer a.workers.Done()
		ctx, cancel := context.WithTimeout(a.background, 5*time.Second)
		defer cancel()
		stamp, pic := changedWallpaper(ctx, old)
		if a.background.Err() != nil {
			return
		}
		a.window.Post(func() {
			watch.checking = false
			current := a.cfg.Peek()
			if pic == nil || current.Source != "system" || current.Wallpaper != cfg.Wallpaper || a.picture.Peek() != previous {
				return
			}
			watch.stamp = stamp
			a.picture.Set(pic)
		})
	}()
}

func changedWallpaper(ctx context.Context, old wallpaperStamp) (wallpaperStamp, *artwork) {
	path, err := platform.Wallpaper(ctx)
	if err != nil {
		return old, nil
	}
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() {
		return old, nil
	}
	stamp := wallpaperStamp{path, info.ModTime(), info.Size()}
	if old == stamp {
		return old, nil
	}
	pic, _, err := loadArt(path)
	if err != nil || ctx.Err() != nil {
		return old, nil
	}
	return stamp, pic
}
