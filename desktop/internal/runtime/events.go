// SPDX-License-Identifier: AGPL-3.0-only
package runtime

import (
	"sync"
	"time"
)

// Record lifecycle events only. The raw configuration, subscription URL,
// controller address, and unrestricted core log never enter these records.
type Event struct {
	Time          time.Time
	Kind, Message string
}
type journal struct {
	mu      sync.Mutex
	records []Event
}

func (j *journal) record(kind, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if len(j.records) >= 300 {
		copy(j.records, j.records[1:])
		j.records = j.records[:299]
	}
	j.records = append(j.records, Event{time.Now(), kind, message})
}
func (r *Coordinator) Events() []Event {
	r.log.mu.Lock()
	defer r.log.mu.Unlock()
	return append([]Event(nil), r.log.records...)
}
