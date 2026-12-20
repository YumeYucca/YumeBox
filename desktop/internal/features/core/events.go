// SPDX-License-Identifier: AGPL-3.0-only

package core

import (
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type journal struct {
	mu      sync.Mutex
	records []Event
	file    *os.File
}

func openJournal(root string) *os.File {
	dir := filepath.Join(root, "logs")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil
	}
	file, err := os.OpenFile(filepath.Join(dir, "runtime.log"), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil
	}
	return file
}

func (j *journal) record(kind, message string) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if len(j.records) >= 300 {
		copy(j.records, j.records[1:])
		j.records = j.records[:299]
	}
	event := Event{Time: time.Now(), Kind: kind, Message: message}
	j.records = append(j.records, event)
	if j.file != nil {
		_, _ = fmt.Fprintf(j.file, "%s %s %s\n", event.Time.Format(time.RFC3339), kind, message)
	}
}
