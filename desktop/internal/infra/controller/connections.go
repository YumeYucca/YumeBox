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
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"io"
	"strconv"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
)

var (
	errInvalidID       = errors.New("控制器返回的连接 ID 无效")
	errInvalidSnapshot = errors.New("invalid connections snapshot")
)

// Keep only the last successful poll of this controller. Entries own their
// backing bytes and never point at live or paused rows (Compare writes rates).
// The ID index doubles as the uniqueness check for the UI's selection keys.
type connectionCache struct {
	rows    map[string]*cachedConnection
	ordered []*cachedConnection // cached prefix in wire order
}

type cachedConnection struct {
	record     connection.Record
	wire       []byte
	start, end int // byte range from upload's value through download's value
}

// Mihomo's TrackerInfo writes the ID first. It is only a lookup hint; the
// complete record, including the ID and start time, must still match.
func (c *connectionCache) find(raw []byte) *cachedConnection {
	if c == nil {
		return nil
	}
	id, ok := bytes.CutPrefix(raw, []byte(`{"id":"`))
	if !ok {
		return nil
	}
	end := bytes.IndexByte(id, '"')
	if end < 0 {
		return nil
	}
	return c.rows[string(id[:end])]
}

// Locate only top-level counters. A nested or repeated property, a different
// wire format, or a schema change must never turn into a counter-only update.
func (c *cachedConnection) locateCounters(dec *jsontext.Decoder, buf *bytes.Reader) {
	buf.Reset(c.wire)
	dec.Reset(buf, json.DefaultOptionsV1())
	if token, err := dec.ReadToken(); err != nil || token.Kind() != '{' {
		return
	}
	start, end := 0, 0
	for dec.PeekKind() != '}' {
		token, err := dec.ReadToken()
		if err != nil {
			return
		}
		key := token.String()
		value, err := dec.ReadValue()
		if err != nil {
			return
		}
		switch {
		case strings.EqualFold(key, "upload"):
			if start != 0 || end != 0 {
				return
			}
			start = int(dec.InputOffset()) - len(value)
		case strings.EqualFold(key, "download"):
			if start == 0 || end != 0 {
				return
			}
			end = int(dec.InputOffset())
		default:
			if start != 0 && end == 0 {
				return // An intervening property is part of the record.
			}
		}
	}
	if start > 0 && end > start {
		c.start, c.end = start, end
	}
}

func (c *cachedConnection) reuse(raw []byte, dst *connection.Record) bool {
	if bytes.Equal(c.wire, raw) {
		*dst = c.record
		return true
	}
	// The full JSON was already validated by ReadValue. Require an exact
	// match on both sides, including metadata, chains, rules and unknowns.
	end := len(raw) - (len(c.wire) - c.end)
	if c.start == 0 || end <= c.start || !bytes.Equal(raw[:c.start], c.wire[:c.start]) || !bytes.Equal(raw[end:], c.wire[c.end:]) {
		return false
	}
	up, down, ok := bytes.Cut(raw[c.start:end], []byte(`,"download":`))
	if !ok {
		return false
	}
	upload, err := strconv.ParseInt(string(up), 10, 64)
	if err != nil {
		return false
	}
	download, err := strconv.ParseInt(string(down), 10, 64)
	if err != nil {
		return false
	}
	*dst = c.record
	dst.Upload, dst.Download = upload, download
	return true
}

// Stream one value at a time on Desktop and Web. A partially received
// or corrupt snapshot cannot change the view or replace the previous cache.
func (c *Client) decodeConnections(ctx context.Context, body io.Reader, length int64, out *traffic.Metrics) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	limited := &io.LimitedReader{R: responseBody(ctx, body), N: maxResponseSize + 1}
	dec := jsontext.NewDecoder(limited, json.DefaultOptionsV1())
	if token, err := dec.ReadToken(); err != nil || token.Kind() != '{' {
		return errInvalidSnapshot
	}
	previous := c.connections.Load()
	var snapshot traffic.Metrics
	var next connectionCache
	for dec.PeekKind() != '}' {
		key, err := dec.ReadToken()
		if err != nil {
			return err
		}
		var dest *int64
		switch strings.ToLower(key.String()) {
		case "uploadtotal":
			dest = &snapshot.UploadTotal
		case "downloadtotal":
			dest = &snapshot.DownloadTotal
		case "memory":
			dest = &snapshot.Memory
		case "connections":
			next = connectionCache{}
			snapshot.Connections, err = next.readRows(dec, previous, length)
			if err != nil {
				return err
			}
			continue
		default:
			if err := dec.SkipValue(); err != nil {
				return err
			}
			continue
		}
		raw, err := dec.ReadValue()
		if err != nil {
			return err
		}
		if err := json.Unmarshal(raw, dest); err != nil {
			return err
		}
	}
	if _, err := dec.ReadToken(); err != nil {
		return err
	}
	if _, err := dec.ReadToken(); err != io.EOF || limited.N == 0 {
		return errInvalidSnapshot
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.connections.Store(&next)
	*out = snapshot
	return nil
}

func (c *connectionCache) readRows(dec *jsontext.Decoder, previous *connectionCache, length int64) ([]connection.Record, error) {
	t, err := dec.ReadToken()
	if err != nil {
		return nil, err
	}
	if t.Kind() == 'n' {
		return nil, nil
	}
	if t.Kind() != '[' {
		return nil, errInvalidSnapshot
	}
	n := 0
	if previous != nil {
		n = len(previous.rows)
	}
	hint := min(4096, max(n+n/8, int(length/512)))
	rows := make([]connection.Record, 0, hint)
	// Hold at most 4 MiB of wire bytes and 8192 decoded rows. Larger
	// responses still render completely, up to the existing request limit.
	budget := 4 << 20
	var shape jsontext.Decoder
	var buf bytes.Reader
	for dec.PeekKind() != ']' {
		raw, err := dec.ReadValue()
		if err != nil {
			return nil, err
		}
		rows = append(rows, connection.Record{})
		i := len(rows) - 1
		dst := &rows[i]
		// The ordered prefix is already unique. Reuse the entire index if
		// every row still matches, and build a new one only on divergence.
		if c.rows == nil && previous != nil && i < len(previous.ordered) {
			entry := previous.ordered[i]
			if len(raw) <= budget && len(entry.wire) <= budget && entry.reuse(raw, dst) {
				budget -= len(entry.wire)
				continue
			}
		}
		if c.rows == nil {
			c.indexPrefix(previous, i, hint)
		}
		entry := previous.find(raw)
		if entry == nil || !entry.reuse(raw, dst) {
			// ReadValue has already checked the JSON syntax.
			if err := jsonv2.Unmarshal(raw, dst, json.DefaultOptionsV1(), json.ReportErrorsWithLegacySemantics(false)); err != nil {
				return nil, err
			}
			entry = nil
		}
		// A duplicate would collide in the virtual list. An empty ID
		// would address all connections in a close request.
		if _, exists := c.rows[dst.ID]; exists || dst.ID == "" {
			return nil, errInvalidID
		}
		if i < 8192 && len(raw) <= budget && (entry == nil || len(entry.wire) <= budget) {
			if entry == nil {
				entry = &cachedConnection{record: *dst, wire: bytes.Clone(raw)}
				entry.locateCounters(&shape, &buf)
			}
			budget -= len(entry.wire)
		} else {
			entry = nil
		}
		c.rows[dst.ID] = entry
		if entry != nil && len(c.ordered) == i {
			c.ordered = append(c.ordered, entry)
		}
	}
	_, err = dec.ReadToken()
	if err == nil && c.rows == nil && previous != nil {
		if len(rows) == len(previous.rows) {
			*c = *previous
		} else if len(rows) != 0 {
			c.indexPrefix(previous, len(rows), len(rows))
		}
	}
	return rows, err
}

func (c *connectionCache) indexPrefix(previous *connectionCache, n, hint int) {
	c.rows = make(map[string]*cachedConnection, hint)
	c.ordered = make([]*cachedConnection, 0, hint)
	if n != 0 {
		c.ordered = append(c.ordered, previous.ordered[:n]...)
		for _, entry := range c.ordered {
			c.rows[entry.record.ID] = entry
		}
	}
}
