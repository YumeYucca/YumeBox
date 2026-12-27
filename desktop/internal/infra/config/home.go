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

package config

import (
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/geo"
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/runtimefiles"
)

// Callers validate the profile UUID before using it as a directory name.
func ProfileHome(root, id string) string {
	if id == "" {
		id = "standby"
	}
	return filepath.Join(root, "runtime", id)
}

func prepareHome(root, home string) error {
	if err := os.MkdirAll(home, 0700); err != nil {
		return err
	}
	for _, name := range geo.Names {
		file := geo.RuntimeName(name)
		src, err := os.Open(filepath.Join(root, file))
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		defer src.Close()
		info, err := src.Stat()
		if err != nil {
			return err
		}
		dest := filepath.Join(home, file)
		if old, err := os.Stat(dest); err == nil && !old.ModTime().Before(info.ModTime()) {
			continue
		}
		if err = runtimefiles.Copy(src, info, dest); err != nil {
			return err
		}
	}
	return nil
}

// MigrateProfiles runs before starting a kernel. A service migrates only its
// protected tree, never the user's directories with elevated privileges.
func MigrateProfiles(root, home, legacy string) error {
	entries, err := os.ReadDir(filepath.Join(root, legacy))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Join(root, home, "providers"), 0o700); err != nil {
		return err
	}
	fs, err := os.OpenRoot(root)
	if err != nil {
		return err
	}
	defer fs.Close()
	// Mihomo finds country.mmdb before geoip.metadb. Preserve the former
	// database without letting it shadow updates to the active one.
	old := filepath.Join(home, "country.mmdb")
	if info, err := fs.Lstat(old); err == nil && info.Mode().IsRegular() {
		backup := old + "." + time.Now().UTC().Format("20060102T150405.000000000Z") + ".bak"
		if err := fs.Rename(old, backup); err != nil {
			return err
		}
	}
	var newest time.Time
	var cache string
	archiveCache := func(dir, id string) error {
		path := filepath.Join(dir, "cache.db")
		info, err := fs.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return nil
		}
		backup := filepath.Join(home, "cache", id+".db")
		if _, err := fs.Lstat(backup); !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := fs.MkdirAll(filepath.Dir(backup), 0o700); err != nil {
			return err
		}
		if err := fs.Rename(path, backup); err != nil {
			return err
		}
		if info.ModTime().After(newest) {
			newest, cache = info.ModTime(), backup
		}
		return nil
	}
	if home == "." {
		if err := archiveCache("standby", "standby"); err != nil {
			return err
		}
		_ = fs.Remove("standby")
	}
	for _, entry := range entries {
		id := entry.Name()
		if !entry.IsDir() || !validProfileID(id) {
			continue
		}
		dir := filepath.Join(legacy, id)
		from, to := filepath.Join(dir, "providers"), filepath.Join(home, "providers", id)
		if _, err := fs.Lstat(to); errors.Is(err, os.ErrNotExist) {
			if err := fs.Rename(from, to); err != nil && !errors.Is(err, os.ErrNotExist) {
				return err
			}
		}
		// Only discard regenerable databases. Leave unknown files and any
		// conflicting provider directories alone on a repeated migration.
		for _, name := range []string{"geoip.metadb", "geosite.dat", "GeoLite2-ASN.mmdb", "country.mmdb"} {
			marker := filepath.Join(dir, ".geo-"+name+".version")
			if _, err := fs.Lstat(marker); err == nil || legacy == "profiles" {
				_ = fs.Remove(filepath.Join(dir, name))
				_ = fs.Remove(marker)
			}
		}
		_ = fs.Remove(filepath.Join(dir, "ASN.mmdb"))
		if err := archiveCache(dir, id); err != nil {
			return err
		}
		_ = fs.Remove(dir) // Only succeeds for empty directories.
	}
	// Bolt databases cannot be concatenated. Prefer the most recently used
	// cache, preserving the rest if a user needs to recover old selections.
	dest := filepath.Join(home, "cache.db")
	if _, err := fs.Lstat(dest); cache != "" && errors.Is(err, os.ErrNotExist) {
		if err := fs.Rename(cache, dest); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
		_ = fs.Remove(filepath.Dir(cache))
	}
	_ = fs.Remove(legacy)
	return nil
}
