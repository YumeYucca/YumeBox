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
	"context"

	"github.com/egoist/mygo/ui"
)

func (s *session) pageContext() context.Context {
	ctx, cancel := context.WithCancel(s.ctx)
	ui.OnCleanup(cancel)
	return ctx
}

func (s *session) run(ctx context.Context, work func(context.Context) error, finish func(error)) {
	view := ui.Current()
	go func() {
		err := work(ctx)
		view.Post(func() {
			if s.ctx.Err() == nil && ctx.Err() == nil {
				finish(err)
			}
		})
	}()
}

// Writes survive tab changes. Only the originating session may publish results.
func (s *session) write(work func(context.Context) error, finish func(error)) {
	if s.busy.Peek() || s.ctx.Err() != nil {
		return
	}
	s.busy.Set(true)
	s.err.Set(nil)
	s.run(s.ctx, work, func(err error) {
		s.busy.Set(false)
		finish(err)
	})
}
