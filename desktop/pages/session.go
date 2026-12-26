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
	ctx            context.Context
	cancel         context.CancelFunc
	client         *controller.Client
	data           *ui.Signal[*proxy.Snapshot]
	busy           *ui.Signal[bool]
	err            *ui.Signal[string]
	metrics        *ui.Signal[*traffic.Metrics]
	pollError      *ui.Signal[string]
	group          *ui.Signal[string]
	inspectionRev  *ui.Signal[uint64]
	providerItems  *ui.Signal[map[string]providerState]
	providerReads  map[string]context.CancelFunc
	providerWrites map[string]bool
}

func newSession(client *controller.Client) *session {
	ctx, cancel := context.WithCancel(context.Background())
	return &session{
		ctx: ctx, cancel: cancel, client: client,
		data: ui.NewSignal[*proxy.Snapshot](nil), busy: ui.NewSignal(false), err: ui.NewSignal(""),
		metrics: ui.NewSignal(new(traffic.Metrics)), pollError: ui.NewSignal(""), group: ui.NewSignal(""),
		inspectionRev: ui.NewSignal(uint64(0)),
		providerItems: ui.NewSignalFunc(make(map[string]providerState), nil),
		providerReads: make(map[string]context.CancelFunc), providerWrites: make(map[string]bool),
	}
}

func (s *session) refresh(change func(context.Context) error) {
	var next *proxy.Snapshot
	s.write(func(ctx context.Context) error {
		if change != nil {
			if err := change(ctx); err != nil {
				return err
			}
		}
		var err error
		next, err = s.client.Read(ctx)
		return err
	}, func(err error) {
		if err != nil {
			s.err.Set(err.Error())
			return
		}
		s.group.Set(next.PreferredGroup(s.group.Peek()))
		s.data.Set(next)
	})
}

func (s *session) poll(view *ui.Context) {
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
				s.pollError.Set("连接数据已过期：" + err.Error())
				return
			}
			s.pollError.Set("")
			s.metrics.Set(next)
		})
		select {
		case <-s.ctx.Done():
			return
		case <-tick.C:
		}
	}
}
