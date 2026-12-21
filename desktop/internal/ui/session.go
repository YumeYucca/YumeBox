// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"slices"

	"github.com/YumeYucca/YumeBox/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/proxy"
)

// A session belongs to the workspace window.
type session struct {
	address, secret *Signal[string]
	group, query    *Signal[string]
	problem         *Signal[string]
	busy            *Signal[bool]
	data            *Signal[*proxy.Snapshot]
	coreLogs        *Signal[[]model.LogEntry]
	client          *controller.Client
	cancel          context.CancelFunc
	streamCancel    context.CancelFunc
	coreMemory      *Signal[int64]
}

func newSession() *session {
	return &session{
		address: NewSignal("http://127.0.0.1:9090"), secret: NewSignal(""),
		group: NewSignal(""), query: NewSignal(""), problem: NewSignal(""),
		busy: NewSignal(false), data: NewSignal[*proxy.Snapshot](nil),
		coreLogs:   NewSignalFunc([]model.LogEntry{}, slices.Equal),
		coreMemory: NewSignal[int64](0),
	}
}
