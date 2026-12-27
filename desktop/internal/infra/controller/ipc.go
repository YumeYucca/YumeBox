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

package controller

import (
	"context"
	"errors"
	"net"

	"github.com/YumeYucca/YumeBox/desktop/internal/infra/kernel"
)

// NewIPC carries the REST API and log stream over the same private transport.
// The synthetic URL supplies HTTP framing only. No TCP fallback or profile
// secret is used, and remote controllers cannot select this dialer.
func NewIPC(endpoint string) (*Client, error) {
	if !kernel.ValidEndpoint(endpoint) {
		return nil, errors.New("内核监听地址无效")
	}
	c, err := New("http://localhost", "")
	if err != nil {
		return nil, err
	}
	dial := func(ctx context.Context, _, _ string) (net.Conn, error) {
		return dialIPC(ctx, endpoint)
	}
	t := controllerTransport.Clone()
	t.DialContext = dial
	c.client.Transport = t
	c.stream = streamTransport.Clone()
	c.stream.DialContext = dial
	c.endpoint = endpoint
	return c, nil
}
