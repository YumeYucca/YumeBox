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

package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

// Keep the existing JSON field names, but store each leaf independently so
// editing Tunnel.MTU cannot replace Tunnel.Stack or a runtime mode change.
var preferenceFields = func() map[string][]int {
	fields := make(map[string][]int)
	var visit func(reflect.Type, string, []int)
	visit = func(t reflect.Type, prefix string, parent []int) {
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			if !field.IsExported() {
				continue
			}
			index := append(parent[:len(parent):len(parent)], field.Index...)
			if field.Anonymous {
				visit(field.Type, prefix, index)
			} else if field.Type.Kind() == reflect.Struct {
				visit(field.Type, prefix+field.Name+".", index)
			} else {
				fields[prefix+field.Name] = index
			}
		}
	}
	visit(reflect.TypeFor[model.Settings](), "", nil)
	return fields
}()

func (s *Store) LoadSettings() (model.Settings, error) {
	cfg := model.Defaults()
	tx, err := s.db.Begin()
	if err != nil {
		return cfg, err
	}
	defer tx.Rollback()
	var legacy []byte
	err = tx.QueryRow(`SELECT value FROM state WHERE id='settings'`).Scan(&legacy)
	switch {
	case err == nil:
		if err := json.Unmarshal(legacy, &cfg); err != nil {
			return cfg, err
		}
		if err := normalizeSettings(tx, &cfg); err != nil {
			return cfg, err
		}
		if err := writePreferences(tx, nil, cfg); err != nil {
			return cfg, err
		}
		if _, err := tx.Exec(`DELETE FROM state WHERE id='settings'`); err != nil {
			return cfg, err
		}
	case errors.Is(err, sql.ErrNoRows):
		if err := readPreferences(tx, &cfg); err != nil {
			return cfg, err
		}
		before := cfg
		if err := normalizeSettings(tx, &cfg); err != nil {
			return cfg, err
		}
		if before != cfg {
			if err := writePreferences(tx, &before, cfg); err != nil {
				return cfg, err
			}
		}
	default:
		return cfg, err
	}
	return cfg, tx.Commit()
}

func normalizeSettings(tx *sql.Tx, cfg *model.Settings) error {
	// The old list had no persisted selection. Prefill its first address
	// without connecting or deleting the other saved entries.
	if cfg.Schema < 2 {
		var raw []byte
		err := tx.QueryRow(`SELECT value FROM entries WHERE kind='backends' ORDER BY position LIMIT 1`).Scan(&raw)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			var first legacyBackend
			if err := json.Unmarshal(raw, &first); err != nil {
				return err
			}
			cfg.ControllerAddress = first.Endpoint
		}
	}
	cfg.Normalize()
	return nil
}

func readPreferences(tx *sql.Tx, cfg *model.Settings) error {
	rows, err := tx.Query(`SELECT key, value FROM preferences`)
	if err != nil {
		return err
	}
	defer rows.Close()
	values := reflect.ValueOf(cfg).Elem()
	for rows.Next() {
		var key string
		var raw sql.RawBytes
		if err := rows.Scan(&key, &raw); err != nil {
			return err
		}
		if index, ok := preferenceFields[key]; ok {
			if err := json.Unmarshal(raw, values.FieldByIndex(index).Addr().Interface()); err != nil {
				return fmt.Errorf("preferences.%s: %w", key, err)
			}
		}
	}
	return rows.Err()
}

func (s *Store) SaveSettings(previous, next model.Settings) error {
	if previous == next {
		return nil
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := writePreferences(tx, &previous, next); err != nil {
		return err
	}
	return tx.Commit()
}

func writePreferences(tx *sql.Tx, previous *model.Settings, next model.Settings) error {
	before, after := reflect.ValueOf(previous).Elem(), reflect.ValueOf(next)
	for key, index := range preferenceFields {
		value := after.FieldByIndex(index)
		if previous != nil && value.Equal(before.FieldByIndex(index)) {
			continue
		}
		raw, err := json.Marshal(value.Interface())
		if err != nil {
			return err
		}
		if _, err := tx.Exec(`INSERT INTO preferences(key, value) VALUES(?, ?)
			ON CONFLICT(key) DO UPDATE SET value=excluded.value`, key, raw); err != nil {
			return err
		}
	}
	return nil
}
