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
	"net/http"
	"strconv"
)

type Rule struct {
	Index                *int
	Type, Payload, Proxy string
	Size                 int
	Extra                *struct {
		Disabled            bool
		HitCount, MissCount uint64
		HitAt, MissAt       string
	}
}

func (c *Client) Rules(ctx context.Context) ([]Rule, error) {
	var result struct{ Rules []Rule }
	if err := c.request(ctx, http.MethodGet, "/rules", nil, &result); err != nil {
		return nil, err
	}
	if result.Rules == nil {
		return nil, errors.New("无法读取控制器响应，请检查接口地址")
	}
	return result.Rules, nil
}

var ErrRuleChanged = errors.New("规则已变化，请重新选择")

func (c *Client) SetRuleDisabled(ctx context.Context, rule Rule, disabled bool) error {
	// The endpoint identifies a rule only by position. Don't apply a stale
	// selection after a profile reload has changed the order.
	if rule.Index == nil || *rule.Index < 0 || rule.Extra == nil {
		return ErrRuleChanged
	}
	current, err := c.Rules(ctx)
	if err != nil {
		return err
	}
	i := *rule.Index
	if i >= len(current) {
		return ErrRuleChanged
	}
	r := current[i]
	if r.Index == nil || *r.Index != i || r.Extra == nil || r.Type != rule.Type || r.Payload != rule.Payload || r.Proxy != rule.Proxy {
		return ErrRuleChanged
	}
	if r.Extra.Disabled == disabled {
		return nil
	}
	body, err := json.Marshal(map[string]bool{strconv.Itoa(i): disabled})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPatch, "/rules/disable", body, nil)
}
