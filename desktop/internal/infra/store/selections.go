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

// Do not resurrect a selection if the profile was deleted while the
// controller request was in flight.
func (s *Store) SaveSelection(profile string, group, member [32]byte) error {
	_, err := s.db.Exec(`INSERT INTO selections(profile,policy,member)
		SELECT id,?,? FROM entries WHERE kind='profiles' AND id=?
		ON CONFLICT(profile,policy) DO UPDATE SET member=excluded.member
		WHERE member<>excluded.member`, group[:], member[:], profile)
	return err
}

func (s *Store) LoadSelections(profile string) (map[[32]byte][32]byte, error) {
	rows, err := s.db.Query(`SELECT policy, member FROM selections WHERE profile=?`, profile)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	choices := make(map[[32]byte][32]byte)
	for rows.Next() {
		var group, member []byte
		if err := rows.Scan(&group, &member); err != nil {
			return nil, err
		}
		if len(group) != 32 || len(member) != 32 {
			continue
		}
		choices[[32]byte(group)] = [32]byte(member)
	}
	return choices, rows.Err()
}
