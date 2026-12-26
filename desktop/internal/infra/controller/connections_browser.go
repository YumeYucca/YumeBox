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
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

// Decode directly from Fetch so each poll avoids buffering and copying the
// entire body before the browser gets its first chance to handle input.
func (c *Client) decodeConnections(ctx context.Context, body io.Reader, length int64, out *traffic.Metrics) error {
	limited := &io.LimitedReader{R: body, N: maxResponseSize + 1}
	dec := json.NewDecoder(limited)
	invalid := errors.New("invalid connections snapshot")
	if err := ctx.Err(); err != nil {
		return err
	}
	if token, err := dec.Token(); err != nil || token != json.Delim('{') {
		return invalid
	}
	var snapshot traffic.Metrics
	deadline := time.Now().Add(4 * time.Millisecond)
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			return err
		}
		var dest any
		switch strings.ToLower(key.(string)) {
		case "uploadtotal":
			dest = &snapshot.UploadTotal
		case "downloadtotal":
			dest = &snapshot.DownloadTotal
		case "memory":
			dest = &snapshot.Memory
		case "connections":
			token, err := dec.Token()
			snapshot.Connections = nil
			if err != nil {
				return err
			}
			if token == nil {
				continue
			}
			if token != json.Delim('[') {
				return invalid
			}
			// LuCI usually has no Content-Length. Use the last row count
			// with a little headroom, never the previous snapshot's storage.
			hint := 0
			if dec.More() {
				n := int(c.lastRows.Load())
				hint = min(4096, max(n+n/8, int(length/512)))
			}
			rows := make([]connection.Record, 0, hint)
			for dec.More() {
				if len(rows)%8 == 0 && time.Now().After(deadline) {
					// Gosched alone cannot give control back to JavaScript.
					select {
					case <-ctx.Done():
						return ctx.Err()
					case <-time.After(time.Millisecond):
					}
					deadline = time.Now().Add(4 * time.Millisecond)
				}
				rows = append(rows, connection.Record{})
				if err := dec.Decode(&rows[len(rows)-1]); err != nil {
					return err
				}
			}
			if token, err := dec.Token(); err != nil || token != json.Delim(']') {
				return invalid
			}
			snapshot.Connections = rows
			continue
		default:
			dest = new(json.RawMessage)
		}
		if err := dec.Decode(dest); err != nil {
			return err
		}
	}
	if token, err := dec.Token(); err != nil || token != json.Delim('}') {
		return invalid
	}
	if _, err := dec.Token(); err != io.EOF || limited.N == 0 {
		return invalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.lastRows.Store(int32(len(snapshot.Connections)))
	*out = snapshot
	return nil
}
