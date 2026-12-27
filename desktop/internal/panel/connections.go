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

package panel

import (
	"net"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/connection"
	"github.com/YumeYucca/YumeBox/desktop/internal/traffic"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type ConnectionField struct {
	ID               connection.Column
	Title            string
	Weight, MinWidth float32
}

var ConnectionFields = [...]ConnectionField{
	{connection.Process, "进程", 1.65, 0},
	{connection.Host, "主机", 2.25, 0},
	{connection.Network, "协议", .85, 750},
	{connection.Chain, "代理链路", 1.7, 560},
	{connection.Rule, "规则", 1.25, 920},
	{connection.Upload, "上传", 1.12, 0},
	{connection.Download, "下载", 1.12, 0},
}

func (f ConnectionField) Numeric() bool {
	return f.ID == connection.Upload || f.ID == connection.Download
}

func (f ConnectionField) Value(c *connection.Record) string {
	switch f.ID {
	case connection.Host:
		return c.Host()
	case connection.Process:
		return ProcessName(c.Metadata.Process)
	case connection.Network:
		return strings.ToUpper(c.Metadata.Network)
	case connection.Chain:
		return strings.Join(c.Chains, " → ")
	case connection.Rule:
		return c.Rule
	case connection.Upload:
		return traffic.FormatBytes(c.Upload)
	default:
		return traffic.FormatBytes(c.Download)
	}
}

func ProcessName(name string) string {
	if len(name) > 4 && strings.EqualFold(name[len(name)-4:], ".exe") {
		return name[:len(name)-4]
	}
	return name
}

// Keep the numeric columns readable even when the available space is
// smaller than a desktop table. Headers and cells share these exact widths.
func ConnectionPadding(compact bool) float32 {
	if compact {
		return 3
	}
	return 8
}

func (f ConnectionField) Layout(st Style, compact bool) s.Attr {
	padding := s.Padding(0, ConnectionPadding(compact))
	if compact && f.Numeric() {
		return s.Of(s.Width(st.Px(72)), s.NoShrink(true), padding)
	}
	return s.Of(s.Basis(0), s.Grow(f.Weight), s.MinWidth(0), padding)
}

// SameConnectionRows compares the stable cells and selection keys of
// active rows. Transfers have their own bindings on visible rows.
func SameConnectionRows(previous, next []*connection.Record) bool {
	return slices.EqualFunc(previous, next, func(a, b *connection.Record) bool {
		return a == b || a.ID == b.ID && a.Start == b.Start && a.Host() == b.Host() &&
			a.Metadata.Process == b.Metadata.Process && a.Metadata.ProcessPath == b.Metadata.ProcessPath &&
			a.Metadata.Network == b.Metadata.Network && a.Rule == b.Rule && slices.Equal(a.Chains, b.Chains)
	})
}

// ConnectionColumn shares the immutable styles of a column across the
// virtual rows mounted while scrolling or sorting.
type ConnectionColumn struct {
	ConnectionField
	cell, text s.Attr
}

func (f ConnectionField) Column(st Style, compact bool) ConnectionColumn {
	size := float32(13)
	if compact && f.Numeric() {
		size = 12
	}
	cell := f.Layout(st, compact)
	text := s.Of(s.FontSize(st.Px(size)), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0))
	switch {
	case f.ID == connection.Process:
		text = s.Of(text, s.FontWeight(500))
	case f.Numeric():
		text = s.Of(cell, text, s.TextAlign(s.End), s.FontFeatures("tnum"))
	case f.ID == connection.Host:
		text = s.Of(cell, text)
	default:
		text = s.Of(cell, text, s.TextColor(st.Muted))
	}
	return ConnectionColumn{ConnectionField: f, cell: cell, text: text}
}

func (f ConnectionColumn) Render(c *connection.Record, current func() *connection.Record, glyph func()) {
	if f.Numeric() {
		ui.Text(func() string { return f.Value(current()) }).Style(f.text).TooltipTruncated()
		return
	}
	value := f.Value(c)
	if f.ID == connection.Process {
		if value == "" {
			ui.Box().Style(f.cell)
			return
		}
		ui.Row().Style(f.cell, s.Align(s.Center), s.Gap(7)).Children(func() {
			if glyph != nil {
				glyph()
			}
			name := ui.Text(value).Style(f.text)
			if path := c.Metadata.ProcessPath; path != "" {
				name.Tooltip(path)
			} else {
				name.TooltipTruncated()
			}
		})
		return
	}
	if value == "" {
		value = "—"
	}
	ui.Text(value).Style(f.text).TooltipTruncated()
}

type Field struct{ Label, Value string }

// Keep the two fixed detail sections comparable. Rate-only updates
// can leave the selected text and its scroll position intact.
type ConnectionSection [6]Field

func ConnectionDetails(c *connection.Record, chain func([]string) string) (left, right ConnectionSection) {
	m := &c.Metadata
	endpoint := func(host, port string) string {
		if host != "" && port != "" {
			return net.JoinHostPort(host, port)
		}
		return host
	}
	return ConnectionSection{
		{"协议", strings.TrimSpace(strings.ToUpper(m.Network) + "  " + m.Type)},
		{"代理链路", chain(c.Chains)},
		{"规则", strings.TrimSpace(c.Rule + "  " + c.RulePayload)},
		{"进程路径", m.ProcessPath},
		{"来源", endpoint(m.SourceIP, m.SourcePort)},
		{"入站", strings.TrimSpace(m.InboundName + "  " + endpoint(m.InboundIP, m.InboundPort))},
	}, ConnectionSection{
		{"目的地", c.Destination()},
		{"远端地址", m.RemoteDestination},
		{"嗅探域名", m.SniffHost},
		{"DNS 模式", m.DNSMode},
		{"目标地区", strings.Join(m.DestinationGeoIP, ", ")},
		{"ASN", m.DestinationIPASN},
	}
}
