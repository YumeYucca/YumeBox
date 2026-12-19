// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"

	"github.com/YumeYucca/YumeBox-Desktop/internal/controller"
	"github.com/YumeYucca/YumeBox-Desktop/internal/proxy"

	"github.com/egoist/mygo/ui"
)

// A session belongs to one window. Only the UI thread reads or writes its signals.
type session struct {
	address, secret *ui.Signal[string]
	group, query    *ui.Signal[string]
	problem         *ui.Signal[string]
	busy            *ui.Signal[bool]
	data            *ui.Signal[*proxy.Snapshot]
	client          *controller.Client
	cancel          context.CancelFunc
}

func newSession() *session {
	return &session{
		address: ui.NewSignal("http://127.0.0.1:9090"), secret: ui.NewSignal(""),
		group: ui.NewSignal(""), query: ui.NewSignal(""), problem: ui.NewSignal(""),
		busy: ui.NewSignal(false), data: ui.NewSignal[*proxy.Snapshot](nil),
	}
}
