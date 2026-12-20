// SPDX-License-Identifier: AGPL-3.0-only

// Package store persists application state in SQLite. It is an adapter for the
// repository ports and knows nothing about the UI or feature workflows.
package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"

	_ "modernc.org/sqlite"
)

type Store struct {
	db   *sql.DB
	Root string
}

func Directory() (string, error) {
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
	db, err := sql.Open("sqlite", filepath.Join(root, "yumebox.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	_, err = db.Exec(`PRAGMA busy_timeout=5000;
 CREATE TABLE IF NOT EXISTS state (id TEXT PRIMARY KEY, value BLOB NOT NULL);
 CREATE TABLE IF NOT EXISTS breakdown (backend TEXT, day TEXT,kind TEXT,name TEXT,up INTEGER,down INTEGER,PRIMARY KEY(backend,day,kind,name));
 CREATE TABLE IF NOT EXISTS traffic (backend TEXT, day TEXT, up INTEGER, down INTEGER, PRIMARY KEY(backend,day));`)
	if err != nil {
		db.Close()
		return nil, err
	}
	return &Store{db: db, Root: root}, nil
}

func (s *Store) Close() error    { return s.db.Close() }
func (s *Store) RootDir() string { return s.Root }

func (s *Store) Load(key string, target any) error {
	var raw []byte
	err := s.db.QueryRow("SELECT value FROM state WHERE id=?", key).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, target)
}

func (s *Store) Save(key string, value any) error {
	raw, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = s.db.Exec("INSERT OR REPLACE INTO state(id,value) VALUES(?,?)", key, raw)
	return err
}

func (s *Store) LoadSettings() (model.Settings, error) {
	cfg := model.Defaults()
	err := s.Load("settings", &cfg)
	if err == nil {
		cfg.Normalize()
	}
	return cfg, err
}

func (s *Store) SaveSettings(cfg model.Settings) error { return s.Save("settings", cfg) }

func (s *Store) LoadProfiles() (model.Library, error) {
	var lib model.Library
	err := s.Load("profiles", &lib)
	return lib, err
}

func (s *Store) SaveProfiles(lib model.Library) error {
	if err := lib.Validate(); err != nil {
		return err
	}
	return s.Save("profiles", lib)
}

func (s *Store) LoadBackends() ([]model.Backend, error) {
	var list []model.Backend
	err := s.Load("backends", &list)
	return list, err
}

func (s *Store) SaveBackends(list []model.Backend) error { return s.Save("backends", list) }

func (s *Store) LoadRestoreSnapshot() (model.Bundle, error) {
	var bundle model.Bundle
	err := s.Load("before-restore", &bundle)
	return bundle, err
}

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

// The snapshot and replacement must commit together, even across a crash.
func (s *Store) Commit(ctx context.Context, state model.RestoreState) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	items := []struct {
		name  string
		value any
	}{
		{"before-restore", state.Snapshot}, {"profiles", state.Profiles}, {"settings", state.Settings}, {"backends", state.Backends},
	}
	for _, item := range items {
		data, err := json.Marshal(item.value)
		if err != nil {
			return err
		}
		if _, err = tx.ExecContext(ctx, "INSERT OR REPLACE INTO state(id,value) VALUES(?,?)", item.name, data); err != nil {
			return err
		}
	}
	return tx.Commit()
}

var _ ports.Store = (*Store)(nil)
var _ ports.SettingsStore = (*Store)(nil)
var _ ports.ProfileStore = (*Store)(nil)
var _ ports.BackendStore = (*Store)(nil)
