// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/YumeYucca/YumeBox-Desktop/internal/substore"
)

const desktopFile = "desktop/settings-v1.json"
const subDir = "files/substore-data/"
const subMarker = "desktop/substore-v1"

var accentPattern = regexp.MustCompile("^#[A-Fa-f0-9]{6}$")

func (b *Bundle) WithDesktop(cfg storage.Settings, service substore.Config) {
	cfg.Wallpaper = ""
	b.Desktop = &Desktop{Version: 1, Settings: cfg, Service: service}
}
func (d Desktop) validate() error {
	c := d.Settings
	if d.Version != 1 || c.Wallpaper != "" || c.Port < 1 || c.Port > 65535 || !accentPattern.MatchString(c.Accent) || !slices.Contains(storage.Blends, c.Blend) || c.Clarity < 0 || c.Clarity > 1 || c.Zoom < 1 || c.Zoom > 4 || c.BiasX < -1 || c.BiasX > 1 || c.BiasY < -1 || c.BiasY > 1 || c.Blur < 0 || c.Blur > 100 || c.Contrast < 0 || c.Contrast > 3 || c.Saturation < 0 || c.Saturation > 3 || c.Brightness < -1 || c.Brightness > 1 || c.Noise < 0 || c.Noise > .1 {
		return errors.New("桌面设置版本或参数无效")
	}
	return d.Service.Validate()
}
func validSubPath(name string) bool {
	return fs.ValidPath(name) && name != "." && !strings.ContainsAny(name, "\\:\x00") && filepath.IsLocal(name)
}
func (b *Bundle) LoadSubData(root string) error {
	base := filepath.Join(root, "data")
	b.SubData = map[string][]byte{}
	var total int
	return filepath.WalkDir(base, func(path string, entry fs.DirEntry, err error) error {
		if path == base && errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if entry.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(base, path)
		name := filepath.ToSlash(rel)
		if err != nil || !entry.Type().IsRegular() || !validSubPath(name) {
			return errors.New("Sub-Store 目录包含非普通文件")
		}
		file, err := os.Open(path)
		if err != nil {
			return err
		}
		defer file.Close()
		data, err := profile.Read(file)
		if err != nil {
			return err
		}
		total += len(data)
		if total > maxTotal || len(b.SubData) >= 9000 {
			return errors.New("Sub-Store 备份过大")
		}
		b.SubData[name] = data
		return nil
	})
}

// Install only into a fresh private directory. Keep the previous directory
// until the SQLite transaction succeeds so a failed commit can be reversed.
func (b Bundle) RestoreSubData(root string, commit func() error) error {
	if b.SubData == nil {
		return commit()
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	temp, err := os.MkdirTemp(root, "restore-")
	if err != nil {
		return err
	}
	defer func() {
		if temp != "" {
			os.RemoveAll(temp)
		}
	}()
	stage := filepath.Join(temp, "new")
	if err := os.Mkdir(stage, 0700); err != nil {
		return err
	}
	for name, data := range b.SubData {
		if !validSubPath(name) {
			return errors.New("无效 Sub-Store 文件名")
		}
		path := filepath.Join(stage, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			return err
		}
	}
	live, old := filepath.Join(root, "data"), filepath.Join(temp, "old")
	err = os.Rename(live, old)
	existed := err == nil
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	err = os.Rename(stage, live)
	if err == nil {
		if err = commit(); err == nil {
			return nil
		}
		if undo := os.Rename(live, stage); undo != nil {
			temp = ""
			return errors.Join(err, undo)
		}
	}
	if existed {
		if undo := os.Rename(old, live); undo != nil {
			temp = ""
			return errors.Join(err, undo)
		}
	}
	return err
}
