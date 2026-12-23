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

import "time"

func (s *Store) RecordTraffic(source string, up, down int64) error {
	if up <= 0 && down <= 0 {
		return nil
	}
	day := time.Now().Format(time.DateOnly)
	_, err := s.db.Exec("INSERT INTO traffic VALUES(?,?,?,?) ON CONFLICT(backend,day) DO UPDATE SET up=up+excluded.up,down=down+excluded.down", source, day, up, down)
	return err
}
