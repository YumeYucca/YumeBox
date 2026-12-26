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

package webstate

import (
	"context"
	"testing"
	"testing/synctest"
	"time"
)

func TestVisibilityResumeAndCancel(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var page Visibility
		done := make(chan uint64, 1)
		go func() {
			n, _ := page.Wait(t.Context(), time.Second)
			done <- n
		}()
		synctest.Wait()
		page.setHidden(true)
		time.Sleep(5 * time.Second)
		if len(done) != 0 {
			t.Fatal("polled while hidden")
		}
		page.setHidden(false)
		synctest.Wait()
		if len(done) != 1 || <-done != 2 {
			t.Fatal("did not refresh on resume")
		}
		page.setHidden(true)
		ctx, stop := context.WithCancel(t.Context())
		stop()
		if _, ok := page.Wait(ctx, 0); ok {
			t.Fatal("ignored cancellation")
		}
	})
}
