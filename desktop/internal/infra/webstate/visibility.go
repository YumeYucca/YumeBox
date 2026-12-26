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

// Package webstate coordinates work that should pause in a hidden browser tab.
package webstate

import (
	"context"
	"sync"
	"time"
)

type Visibility struct {
	mu         sync.Mutex
	hidden     bool
	changed    chan struct{}
	generation uint64
}

var Page Visibility

func (v *Visibility) setHidden(hidden bool) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if hidden != v.hidden {
		v.hidden = hidden
		v.generation++
		if v.changed != nil {
			close(v.changed)
			v.changed = nil
		}
	}
}

func (v *Visibility) Generation() uint64 {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.generation
}

// Wait returns when visible and due. Becoming visible starts a new interval
// immediately, even when a background timer has been throttled.
func (v *Visibility) Wait(ctx context.Context, delay time.Duration) (uint64, bool) {
	for {
		v.mu.Lock()
		if v.changed == nil {
			v.changed = make(chan struct{})
		}
		hidden, changed, generation := v.hidden, v.changed, v.generation
		v.mu.Unlock()
		var timeout <-chan time.Time
		if !hidden {
			if delay <= 0 {
				return generation, ctx.Err() == nil
			}
			timeout = time.After(delay)
		}
		select {
		case <-ctx.Done():
			return 0, false
		case <-changed:
			delay = 0
		case <-timeout:
			delay = 0
		}
	}
}
