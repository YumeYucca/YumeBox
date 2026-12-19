// SPDX-License-Identifier: AGPL-3.0-only
package storage

import (
	"time"
)

// A sample has one authoritative total and two independent breakdowns. Never
// sum the breakdowns into the total: the same byte belongs to both dimensions.
type Attribution struct {
	Process string
	Node    string
	Up      int64
	Down    int64
}
type Breakdown struct {
	Kind string
	Name string
	Up   int64
	Down int64
}

func (s *Store) RecordTraffic(source string, up, down int64, entries []Attribution) error {
	if up <= 0 && down <= 0 {
		return nil
	}
	day := time.Now().Format(time.DateOnly)
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	_, err = tx.Exec("INSERT INTO traffic VALUES(?,?,?,?) ON CONFLICT(backend,day) DO UPDATE SET up=up+excluded.up,down=down+excluded.down", source, day, up, down)
	if err != nil {
		return err
	}
	type key struct{ kind, name string }
	type volume struct{ up, down int64 }
	buckets := make(map[key]volume)
	add := func(kind, name string, u, d int64) {
		if name == "" {
			name = "未归属"
		}
		k := key{kind, name}
		v := buckets[k]
		v.up += u
		v.down += d
		buckets[k] = v
	}
	leftUp, leftDown := up, down
	for _, entry := range entries {
		u, d := min(leftUp, max(0, entry.Up)), min(leftDown, max(0, entry.Down))
		if u == 0 && d == 0 {
			continue
		}
		add("进程", entry.Process, u, d)
		add("节点", entry.Node, u, d)
		leftUp -= u
		leftDown -= d
	}
	if leftUp > 0 || leftDown > 0 {
		for _, kind := range []string{"进程", "节点"} {
			add(kind, "", leftUp, leftDown)
		}
	}
	stmt, err := tx.Prepare("INSERT INTO breakdown VALUES(?,?,?,?,?,?) ON CONFLICT(backend,day,kind,name) DO UPDATE SET up=up+excluded.up,down=down+excluded.down")
	if err != nil {
		return err
	}
	defer stmt.Close()
	for k, v := range buckets {
		if _, err = stmt.Exec(source, day, k.kind, k.name, v.up, v.down); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (s *Store) Breakdown(source string, days int) ([]Breakdown, error) {
	rows, err := s.db.Query("SELECT kind,name,SUM(up),SUM(down) FROM breakdown WHERE backend=? AND day>=? GROUP BY kind,name ORDER BY SUM(up)+SUM(down) DESC", source, time.Now().AddDate(0, 0, 1-days).Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []Breakdown
	for rows.Next() {
		var it Breakdown
		if err = rows.Scan(&it.Kind, &it.Name, &it.Up, &it.Down); err != nil {
			return nil, err
		}
		list = append(list, it)
	}
	return list, rows.Err()
}
