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
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

// Decode one record at a time. A full Unmarshal validates the entire array
// before decoding it, monopolizing the browser's event loop on large snapshots.
func decodeConnections(ctx context.Context, data []byte, out *traffic.Metrics) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	invalid := errors.New("invalid connections snapshot")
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
			rows := make([]connection.Record, 0, min(4096, len(data)/512))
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
	if _, err := dec.Token(); err != io.EOF {
		return invalid
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	*out = snapshot
	return nil
}
