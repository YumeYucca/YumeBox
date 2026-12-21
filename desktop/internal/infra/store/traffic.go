// SPDX-License-Identifier: AGPL-3.0-only

package store

import "time"

func (s *Store) RecordTraffic(source string, up, down int64) error {
	if up <= 0 && down <= 0 {
		return nil
	}
	day := time.Now().Format(time.DateOnly)
	_, err := s.db.Exec("INSERT INTO traffic VALUES(?,?,?,?) ON CONFLICT(backend,day) DO UPDATE SET up=up+excluded.up,down=down+excluded.down", source, day, up, down)
	return err
}
