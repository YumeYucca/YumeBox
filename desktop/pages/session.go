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
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	"github.com/egoist/mygo/ui"
)

// A session owns all requests to one endpoint, including the initial read.
type session struct {
	ctx    context.Context
	cancel context.CancelFunc
	client *controller.Client
	data   *ui.Signal[*proxy.Snapshot]
	busy   *ui.Signal[bool]
	err    *ui.Signal[string]
}

func (s *session) refresh(change func(context.Context) error) {
	if s.busy.Peek() {
		return
	}
	s.busy.Set(true)
	s.err.Set("")
	view := ui.Current()
	go func() {
		var next *proxy.Snapshot
		var err error
		if change != nil {
			err = change(s.ctx)
		}
		if err == nil {
			next, err = s.client.Read(s.ctx)
		}
		view.Post(func() {
			if s.ctx.Err() != nil {
				return
			}
			s.busy.Set(false)
			if err != nil {
				s.err.Set(err.Error())
				return
			}
			s.data.Set(next)
		})
	}()
}

func (s *session) poll(view *ui.Context, metrics *ui.Signal[*traffic.Metrics], problem *ui.Signal[string]) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var previous *traffic.Metrics
	for {
		next := new(traffic.Metrics)
		err := s.client.Connections(s.ctx, next)
		if err == nil {
			next.Compare(previous, time.Now())
			previous = next
		}
		view.Post(func() {
			if s.ctx.Err() != nil {
				return
			}
			if err != nil {
				problem.Set(err.Error())
				return
			}
			problem.Set("")
			metrics.Set(next)
		})
		select {
		case <-s.ctx.Done():
			return
		case <-tick.C:
		}
	}
}
