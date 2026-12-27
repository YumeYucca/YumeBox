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

package controller

import (
	"syscall/js"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/webasset"
)

// Only called by controller goroutines. Gosched does not release the
// browser thread. Post ordinary tasks so a chain of boosted continuations
// doesn't keep input and timers waiting for the entire response.
func init() {
	if ctor := js.Global().Get("MessageChannel"); ctor.Type() == js.TypeFunction {
		// One channel for the lifetime of this WASM instance. Each task
		// resumes one waiting reader, including overlapping controller calls.
		channel := ctor.New()
		next := make(chan struct{})
		channel.Get("port1").Set("onmessage", js.FuncOf(func(js.Value, []js.Value) any {
			next <- struct{}{}
			return nil
		}))
		sender := channel.Get("port2")
		yieldDecode = func() {
			sender.Call("postMessage", 0)
			<-next
		}
	} else if scheduler := js.Global().Get("scheduler"); scheduler.Truthy() && scheduler.Get("yield").Type() == js.TypeFunction {
		yieldDecode = func() { webasset.Await(scheduler.Call("yield")) }
	} else {
		yieldDecode = func() { time.Sleep(time.Millisecond) }
	}
}
