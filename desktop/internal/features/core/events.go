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
