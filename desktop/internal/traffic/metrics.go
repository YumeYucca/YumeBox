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

package traffic

import (
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

const PlotSpan = time.Minute

type Rate struct{ Up, Down int64 }
type sample struct {
	Rate
	start, end time.Time
}

type Metrics struct {
	UploadTotal, DownloadTotal int64
	Memory                     int64
	Connections                []connection.Record
	Closed                     []connection.Record `json:"-"`
	Rate                       `json:"-"`
	Sampled                    time.Time     `json:"-"`
	History                    []model.Usage `json:"-"`
	samples                    []sample
}

func (m *Metrics) Compare(old *Metrics, now time.Time) {
	m.Sampled = now
	if old == nil || old.Sampled.IsZero() {
		return
	}
	elapsed := now.Sub(old.Sampled)
	valid := elapsed > 0 && elapsed <= 5*time.Second
	seconds := elapsed.Seconds()
	// One writer appends beyond the end of the published slice. A paused
	// snapshot only reads its existing prefix.
	history := old.samples
	cutoff := now.Add(-PlotSpan)
	for len(history) > 0 && !history[0].end.After(cutoff) {
		history = history[1:]
	}
	m.samples = history
	if valid && m.UploadTotal >= old.UploadTotal && m.DownloadTotal >= old.DownloadTotal {
		m.Up = int64(float64(m.UploadTotal-old.UploadTotal) / seconds)
		m.Down = int64(float64(m.DownloadTotal-old.DownloadTotal) / seconds)
		m.samples = append(history, sample{m.Rate, old.Sampled, now})
	}
	// Snapshots have unique IDs. A close or insertion in the middle can
	// leave both ends in order; only index the unmatched middle.
	matched := 0
	for matched < min(len(m.Connections), len(old.Connections)) {
		current, previous := &m.Connections[matched], &old.Connections[matched]
		if current.ID != previous.ID {
			break
		}
		if valid {
			compareCounters(current, previous, seconds)
		}
		matched++
	}
	end, oldEnd := len(m.Connections), len(old.Connections)
	for end > matched && oldEnd > matched {
		current, previous := &m.Connections[end-1], &old.Connections[oldEnd-1]
		if current.ID != previous.ID {
			break
		}
		if valid {
			compareCounters(current, previous, seconds)
		}
		end--
		oldEnd--
	}
	var open map[string]*connection.Record
	if matched < oldEnd && matched < end {
		open = make(map[string]*connection.Record, end-matched)
		for i := matched; i < end; i++ {
			open[m.Connections[i].ID] = &m.Connections[i]
		}
	}
	const limit = 500
	for i := matched; i < oldEnd; i++ {
		r := &old.Connections[i]
		if current := open[r.ID]; current != nil {
			if valid {
				compareCounters(current, r, seconds)
			}
		} else if len(m.Closed) < limit {
			if m.Closed == nil {
				// Reserve the retained history and at least the net decrease.
				m.Closed = make([]connection.Record, 0, min(limit, len(old.Closed)+max(1, oldEnd-end)))
			}
			closed := *r
			closed.UploadRate, closed.DownloadRate = 0, 0
			m.Closed = append(m.Closed, closed)
		}
	}
	n := min(len(old.Closed), limit-len(m.Closed))
	if len(m.Closed) == 0 {
		// Published history is read-only. An append must not write into a frozen snapshot.
		m.Closed = old.Closed[:n:n]
	} else {
		m.Closed = append(m.Closed, old.Closed[:n]...)
	}
}

func compareCounters(current, previous *connection.Record, seconds float64) {
	if current.Start == previous.Start {
		current.UploadRate = int64(float64(max(0, current.Upload-previous.Upload)) / seconds)
		current.DownloadRate = int64(float64(max(0, current.Download-previous.Download)) / seconds)
	}
}

// Column distinguishes a measured idle interval from missing history.
type Column struct {
	Rate
	Sampled bool
}

// Columns averages by overlap with each time interval. A missed poll leaves
// a gap instead of shifting older samples to the right.
func (m *Metrics) Columns(span time.Duration, n int) []Column {
	if n <= 0 {
		return nil
	}
	out := make([]Column, n)
	start := m.Sampled.Add(-span)
	samples := m.samples
	for i := range out {
		end := m.Sampled.Add(-span * time.Duration(n-i-1) / time.Duration(n))
		for len(samples) > 0 && !samples[0].end.After(start) {
			samples = samples[1:]
		}
		var up, down, weight float64
		for _, v := range samples {
			if !v.start.Before(end) {
				break
			}
			dt := min(end.Sub(start), v.end.Sub(start)) - max(0, v.start.Sub(start))
			weight += float64(dt)
			up += float64(v.Up) * float64(dt)
			down += float64(v.Down) * float64(dt)
		}
		if weight > 0 {
			out[i] = Column{Rate: Rate{int64(up / weight), int64(down / weight)}, Sampled: true}
		}
		start = end
	}
	return out
}
