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

// Package store persists application state in SQLite. It is an adapter for the
// repository ports and knows nothing about the UI or feature workflows.
package store

import (
	"database/sql"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"

	_ "modernc.org/sqlite"
)

type Store struct {
	db   *sql.DB
	Root string
}

func Directory() (string, error) {
	if runtime.GOOS == "windows" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		dir := filepath.Dir(exe)
		if marker, err := os.Stat(filepath.Join(dir, "portable.txt")); err == nil && marker.Mode().IsRegular() {
			return filepath.Join(dir, "data"), nil
		} else if err != nil && !os.IsNotExist(err) {
			return "", err
		}
	}
	if runtime.GOOS == "linux" {
		root := os.Getenv("XDG_DATA_HOME")
		if !filepath.IsAbs(root) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			root = filepath.Join(home, ".local", "share")
		}
		return filepath.Join(root, "yumebox"), nil
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "YumeBox"), nil
}

func Open(root string) (*Store, error) {
	if err := os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	dsn := (&url.URL{
		Scheme:   "file",
		OmitHost: true,
		Path:     filepath.ToSlash(filepath.Join(root, "yumebox.db")),
		RawQuery: "_pragma=busy_timeout(5000)",
	}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS state (id TEXT PRIMARY KEY, value BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS preferences (key TEXT PRIMARY KEY, value BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS entries (kind TEXT, id TEXT, position INTEGER NOT NULL, value BLOB NOT NULL, PRIMARY KEY(kind,id));
 CREATE TABLE IF NOT EXISTS selections (profile TEXT, policy BLOB NOT NULL CHECK(length(policy)=32), member BLOB NOT NULL CHECK(length(member)=32), PRIMARY KEY(profile,policy));
 CREATE TABLE IF NOT EXISTS traffic (backend TEXT, day TEXT, up INTEGER, down INTEGER, PRIMARY KEY(backend,day));`)
	if err == nil {
		err = migrateCollections(db)
	}
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, Root: root}, nil
}

func (s *Store) Close() error    { return s.db.Close() }
func (s *Store) RootDir() string { return s.Root }

func (s *Store) History(source string, days int) ([]model.Usage, error) {
	rows, err := s.db.Query("SELECT day,up,down FROM traffic WHERE backend=? AND day>=? ORDER BY day DESC", source, time.Now().AddDate(0, 0, 1-days).Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.Usage
	for rows.Next() {
		var line model.Usage
		if err := rows.Scan(&line.Day, &line.Up, &line.Down); err != nil {
			return nil, err
		}
		list = append(list, line)
	}
	return list, rows.Err()
}

var _ ports.Store = (*Store)(nil)
var _ ports.SettingsStore = (*Store)(nil)
var _ ports.ProfileStore = (*Store)(nil)
