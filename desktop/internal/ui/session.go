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

package ui

import (
	"context"
	"maps"
	"slices"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/controller"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
)

// A session belongs to the workspace window.
type session struct {
	address, secret *Signal[string]
	controllerError *Signal[string]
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

func newSession(address, secret string) *session {
	return &session{
		address: NewSignal(address), secret: NewSignal(secret), controllerError: NewSignal(""),
		group: NewSignal(""), query: NewSignal(""), problem: NewSignal(""),
		jobs: NewSignalFunc([]*job{}, slices.Equal), data: NewSignal[*proxy.Snapshot](nil),
		expandedGroups:  NewSignalFunc(map[string]bool{}, maps.Equal),
		expandedResults: NewSignalFunc(map[string]bool{}, maps.Equal),
		coreLogs:        NewSignalFunc([]model.LogEntry{}, slices.Equal),
	}
}
