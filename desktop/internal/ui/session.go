// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"maps"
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
	jobs            *Signal[[]*job]
	data            *Signal[*proxy.Snapshot]
	latencyTests    *proxyTests
	expandedGroups  *Signal[map[string]bool]
	expandedResults *Signal[map[string]bool]
	coreLogs        *Signal[[]model.LogEntry]
	client          *controller.Client
	streamCancel    context.CancelFunc
}

func newSession() *session {
	return &session{
		address: NewSignal("http://127.0.0.1:9090"), secret: NewSignal(""),
		group: NewSignal(""), query: NewSignal(""), problem: NewSignal(""),
		jobs: NewSignalFunc([]*job{}, slices.Equal), data: NewSignal[*proxy.Snapshot](nil),
		expandedGroups:  NewSignalFunc(map[string]bool{}, maps.Equal),
		expandedResults: NewSignalFunc(map[string]bool{}, maps.Equal),
		coreLogs:        NewSignalFunc([]model.LogEntry{}, slices.Equal),
	}
}
