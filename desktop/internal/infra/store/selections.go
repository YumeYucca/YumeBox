// SPDX-License-Identifier: AGPL-3.0-only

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
		choices[[32]byte(group)] = [32]byte(member)
	}
	return choices, rows.Err()
}
