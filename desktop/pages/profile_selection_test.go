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

package pages

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestRouterProfileSelectionKeepsLastClick(t *testing.T) {
	status := func(active string) *RouterStatus {
		lib, err := DecodeLibrary(`{"Active":"` + active + `","Profiles":[{"ID":"a","Name":"A"},{"ID":"b","Name":"B"},{"ID":"c","Name":"C"}]}`)
		if err != nil {
			t.Fatal(err)
		}
		return &RouterStatus{Library: lib, Configured: true, Writable: true}
	}
	var calls []string
	var finish func(*RouterStatus, bool)
	host := &Router{Call: func(action string, draft Settings, done func(*RouterStatus, bool)) {
		calls = append(calls, action+"-"+draft.ID)
		finish = done
	}}
	var r *routerView
	v := ui.NewTester(func() {
		r = newRouter(host, func(k string) string { return k }, func(string, bool) {})
		r.state.Set(*status("a"))
	}, 390, 844)
	defer v.Close()
	r.selectProfile("b")
	r.selectProfile("b")
	r.selectProfile("c")
	r.selectProfile("a")
	if len(calls) != 1 || calls[0] != "select-b" || r.library().Active != "a" {
		t.Fatal("profile writes overlapped or selection was published before confirmation")
	}
	finish(status("b"), false)
	v.Frame()
	if len(calls) != 2 || calls[1] != "select-a" || r.selection.Peek() != "a" || r.library().Active != "b" {
		t.Fatalf("last choice was lost: %v", calls)
	}
	finish(nil, true)
	v.Frame()
	if r.library().Active != "b" || r.selection.Peek() != "" || r.failure.Peek() == "" || len(calls) != 2 {
		t.Fatal("failure must preserve the confirmed choice and release the pending card")
	}
}
