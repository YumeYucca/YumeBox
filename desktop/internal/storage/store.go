// SPDX-License-Identifier: AGPL-3.0-only
package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	_ "modernc.org/sqlite"
)

type Appearance struct {
	Language                                               string
	Source                                                 string
	Zoom, BiasX, BiasY                                     float64
	Blur, Noise, Brightness, Contrast, Saturation, Clarity float64
	Blend                                                  string
	Classic, Still, NoLens                                 bool
}

var Blends = []string{"None", "InfoThin", "InfoRegular", "ColoredThin", "ColoredRegular", "ColoredThick", "PuredRegular", "PuredThick", "OverlayThin", "OverlayThick"}

func MoeDefaults() Appearance {
	return Appearance{Language: "System", Source: "sky", Zoom: 1, Blur: 48, Noise: 0.0035, Brightness: -0.3, Contrast: 0.9, Saturation: 1.15, Clarity: 0.45, Blend: "ColoredThick"}
}

type TunnelSettings struct {
	IPv6, DNS bool
	MTU       int
	Stack     string
}
type Settings struct {
	Kernel string
	Tunnel TunnelSettings
	Appearance
	AccessMode, AccessList string
	Collapsed              bool
	Order, Layout          string
	Network                string
	Port                   int
	Theme                  string
	Accent                 string
	Quote                  string
	Author                 string
	Wallpaper              string
	Flat                   bool
	Tray                   bool
	AutoStart              bool
	Notify, Restart        bool
	UpdateOnStart          bool
	DisableOverrides       bool
}

func Defaults() Settings {
	return Settings{Tunnel: TunnelSettings{MTU: 1500, Stack: "gvisor"}, Appearance: MoeDefaults(), Order: "原始顺序", Layout: "卡片", Network: "系统代理", Port: 7890, Theme: "跟随系统", Accent: "#007339", Quote: "その指で染めてください", Author: "秽翼的尤斯蒂娅", Tray: true}
}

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
		return filepath.Join(root, "yumebox-desktop"), nil
	}
	root, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "YumeBox Desktop"), nil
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
func (s *Store) Close() error { return s.db.Close() }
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

type Usage struct {
	Day      string
	Up, Down int64
}

func (s *Store) History(source string, days int) ([]Usage, error) {
	rows, err := s.db.Query("SELECT day,up,down FROM traffic WHERE backend=? AND day>=? ORDER BY day DESC", source, time.Now().AddDate(0, 0, 1-days).Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Usage
	for rows.Next() {
		var line Usage
		if err := rows.Scan(&line.Day, &line.Up, &line.Down); err != nil {
			return nil, err
		}
		list = append(list, line)
	}
	return list, rows.Err()
}

// The snapshot and replacement must commit together, even across a crash.
func (s *Store) Restore(ctx context.Context, snapshot, profiles any, settings Settings, backends, policy any, service ...any) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	items := []struct {
		name  string
		value any
	}{
		{"before-restore", snapshot}, {"profiles", profiles}, {"settings", settings}, {"backends", backends}, {"wifi", policy},
	}
	if len(service) > 0 {
		items = append(items, struct {
			name  string
			value any
		}{"substore", service[0]})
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
