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
	"github.com/YumeYucca/YumeBox/desktop/internal/infra/webstate"
	"github.com/YumeYucca/YumeBox/desktop/internal/locale"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	desktop "github.com/YumeYucca/YumeBox/desktop/internal/ui"
	"github.com/egoist/mygo/ui"
)

// A session owns all requests to one endpoint, including the initial read.
type session struct {
	language  string
	ctx       context.Context
	cancel    context.CancelFunc
	client    *controller.Client
	data      *ui.Signal[*proxy.Snapshot]
	busy      *ui.Signal[bool]
	err       *ui.Signal[error]
	metrics   *ui.Signal[*traffic.Metrics]
	pollError *ui.Signal[string]
	group     *ui.Signal[string]
	monitor   *desktop.Browser
	lost      func(error)
}

func newSession(client *controller.Client) *session {
	ctx, cancel := context.WithCancel(context.Background())
	return &session{
		language: "Zh", ctx: ctx, cancel: cancel, client: client,
		data: ui.NewSignal[*proxy.Snapshot](nil), busy: ui.NewSignal(false), err: ui.NewSignal[error](nil),
		metrics: ui.NewSignal(new(traffic.Metrics)), pollError: ui.NewSignal(""), group: ui.NewSignal(""),
	}
}

func (s *session) tr(key string) string { return locale.Text(s.language, key) }

var downloadLog func(string)

func (s *session) mount(page *ui.Signal[string]) {
	s.monitor = desktop.NewBrowser(s.ctx, s.language, s.client, page, s.data, s.group, s.metrics, s.pollError)
	s.monitor.SetDownload(downloadLog)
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
			s.err.Set(err)
			return
		}
		s.monitor.Publish(next)
	})
}

func (s *session) poll(view *ui.Context) {
	var previous *traffic.Metrics
	var last uint64
	var delay time.Duration
	failures := 0
	for {
		generation, ok := webstate.Page.Wait(s.ctx, delay)
		if !ok {
			return
		}
		start := time.Now()
		next := new(traffic.Metrics)
		err := s.client.Connections(s.ctx, next)
		if generation != webstate.Page.Generation() {
			failures = 0
			delay = 0
			continue
		}
		if err != nil && s.lost != nil {
			failures++
			// A failed connections feed alone does not mean the controller
			// is offline. Confirm the loss before leaving the current page.
			if failures >= 3 {
				failures = 0
				if probeErr := s.client.Configs(s.ctx, nil); probeErr != nil && s.ctx.Err() == nil {
					view.Post(func() {
						if s.ctx.Err() == nil && generation == webstate.Page.Generation() {
							s.lost(probeErr)
						}
					})
				}
			}
		} else {
			failures = 0
		}
		if err == nil {
			now := time.Now()
			if previous != nil && last != generation {
				// Preserve the graph and closed rows, but leave a sampling gap.
				baseline := *previous
				baseline.Sampled = now
				previous = &baseline
			}
			next.Compare(previous, now)
			last = generation
			previous = next
		}
		view.Post(func() {
			if s.ctx.Err() != nil || generation != webstate.Page.Generation() {
				return
			}
			s.monitor.Tick(time.Now())
			if err != nil {
				s.pollError.Set(s.tr("连接数据已过期：") + controller.Message(err, s.tr))
				return
			}
			s.pollError.Set("")
			s.metrics.Set(next)
		})
		delay = max(250*time.Millisecond, time.Second-time.Since(start))
	}
}
