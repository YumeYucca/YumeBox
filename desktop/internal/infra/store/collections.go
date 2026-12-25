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
	"reflect"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

func profileID(p model.Profile) string { return p.ID }

type legacyBackend struct{ ID, Name, Endpoint string }

func backendID(b legacyBackend) string { return b.ID }

// Split the original JSON collections once. Do not discard either source if
// decoding or writing any entry fails.
func migrateCollections(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for _, kind := range []string{"profiles", "backends"} {
		var raw []byte
		err := tx.QueryRow(`SELECT value FROM state WHERE id=?`, kind).Scan(&raw)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return err
		}
		if kind == "profiles" {
			var lib model.Library
			if err := json.Unmarshal(raw, &lib); err != nil {
				return err
			}
			if err := writeLibrary(tx, model.Library{}, lib); err != nil {
				return err
			}
		} else {
			var list []legacyBackend
			if err := json.Unmarshal(raw, &list); err != nil {
				return err
			}
			if err := writeEntries(tx, kind, nil, list, backendID); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(`DELETE FROM state WHERE id=?`, kind); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func readEntries[T any](db *sql.DB, kind string) ([]T, error) {
	rows, err := db.Query(`SELECT value FROM entries WHERE kind=? ORDER BY position`, kind)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []T
	for rows.Next() {
		var raw sql.RawBytes
		if err := rows.Scan(&raw); err != nil {
			return nil, err
		}
		var item T
		if err := json.Unmarshal(raw, &item); err != nil {
			return nil, err
		}
		list = append(list, item)
	}
	return list, rows.Err()
}

func writeEntries[T any](tx *sql.Tx, kind string, previous, next []T, id func(T) string) error {
	// The library is immutable: selecting another profile shares the same slice.
	if len(previous) == len(next) && (len(next) == 0 || &previous[0] == &next[0]) {
		return nil
	}
	positions := make(map[string]int, len(previous))
	for i, item := range previous {
		positions[id(item)] = i
	}
	for i, item := range next {
		key := id(item)
		old, exists := positions[key]
		delete(positions, key)
		if exists && reflect.DeepEqual(previous[old], item) {
			if old != i {
				if _, err := tx.Exec(`UPDATE entries SET position=? WHERE kind=? AND id=?`, i, kind, key); err != nil {
					return err
				}
			}
			continue
		}
		raw, err := json.Marshal(item)
		if err != nil {
			return err
		}
		if exists {
			_, err = tx.Exec(`UPDATE entries SET position=?, value=? WHERE kind=? AND id=?`, i, raw, kind, key)
		} else {
			_, err = tx.Exec(`INSERT INTO entries(kind,id,position,value) VALUES(?,?,?,?)
				ON CONFLICT(kind,id) DO UPDATE SET position=excluded.position, value=excluded.value`, kind, key, i, raw)
		}
		if err != nil {
			return err
		}
	}
	for key := range positions {
		if _, err := tx.Exec(`DELETE FROM entries WHERE kind=? AND id=?`, kind, key); err != nil {
			return err
		}
		if kind == "profiles" {
			if _, err := tx.Exec(`DELETE FROM selections WHERE profile=?`, key); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Store) LoadProfiles() (model.Library, error) {
	var lib model.Library
	err := s.db.QueryRow(`SELECT value FROM state WHERE id='active-profile'`).Scan(&lib.Active)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return lib, err
	}
	lib.Profiles, err = readEntries[model.Profile](s.db, "profiles")
	return lib, err
}

func writeLibrary(tx *sql.Tx, previous, next model.Library) error {
	if err := writeEntries(tx, "profiles", previous.Profiles, next.Profiles, profileID); err != nil {
		return err
	}
	if previous.Active != next.Active {
		_, err := tx.Exec(`INSERT INTO state(id,value) VALUES('active-profile',?)
			ON CONFLICT(id) DO UPDATE SET value=excluded.value`, next.Active)
		return err
	}
	return nil
}

func (s *Store) SaveProfiles(previous, next model.Library) error {
	if err := next.Validate(); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := writeLibrary(tx, previous, next); err != nil {
		return err
	}
	return tx.Commit()
}
