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
	"fmt"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Members filters by node unless the group name itself matches the query.
func Members(state *proxy.Snapshot, name, term, order string) []proxy.Member {
	if term != "" && strings.Contains(strings.ToLower(name), strings.ToLower(term)) {
		term = ""
	}
	if term == "" && order == "原始顺序" {
		return state.Proxies[name].All
	}
	return state.Members(name, term, order)
}

// NodeCard renders a group member. The latency button has its own activation
// target, separate from the selector card containing it.
func NodeCard(st Style, data ui.Reader[*proxy.Snapshot], group string, member proxy.Member, list bool, name string, detail func() string, icon func(), chip func() ui.Element, choose func(group, node string)) (card, latency ui.Element) {
	node := string(member)
	active := func() bool {
		state := data.Get()
		return state != nil && state.Proxies[group].Now == node
	}
	if list {
		card = ui.Row().Style(s.Align(s.Center))
	} else {
		card = ui.Column().Style(s.Justify(s.Center))
	}
	card.Key(fmt.Sprintf("node-%q-%q", group, node)).Label(node).Checked(active).Style(
		s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.Gap(5), s.Padding(0, 12), s.Radius(16),
	)
	if state := data.Peek(); state != nil && strings.EqualFold(state.Proxies[group].Type, "Selector") {
		card.Focusable().Role(ui.RoleButton).OnClick(func() {
			state := data.Peek()
			if state != nil {
				parent := state.Proxies[group]
				if parent.Now != node && strings.EqualFold(parent.Type, "Selector") {
					choose(group, node)
				}
			}
		})
	}
	part := s.Width(s.Fill)
	if list {
		part = s.Of(s.Grow(1), s.Basis(0))
	}
	line := s.Of(s.Align(s.Center), s.Gap(8), s.MinWidth(0), part)
	text := s.Of(s.Grow(1), s.MinWidth(0), s.SingleLine(true), s.Ellipsis("…"))
	card.Children(func() {
		ui.Row().Style(line).Children(func() {
			if icon != nil {
				icon()
			}
			ui.Text(name).Style(text, s.FontSize(st.Px(14)), s.FontWeight(600), s.TextColor(st.Text)).TooltipTruncated()
		})
		ui.Row().Style(line).Children(func() {
			ui.Text(detail).Style(text, s.FontSize(st.Px(12)), s.TextColor(st.Muted)).TooltipTruncated()
			latency = chip()
		})
	})
	return card, latency
}
