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
	"net/url"

	"github.com/YumeYucca/YumeBox/desktop/internal/proxy"
)

func (c *Client) Read(ctx context.Context) (*proxy.Snapshot, error) {
	var config struct{ Mode string }
	if err := c.request(ctx, http.MethodGet, "/configs", nil, &config); err != nil {
		return nil, err
	}
	var response struct{ Proxies map[string]proxy.Node }
	if err := c.request(ctx, http.MethodGet, "/proxies", nil, &response); err != nil {
		return nil, err
	}
	if config.Mode == "" || response.Proxies == nil {
		return nil, errors.New("控制器未返回运行模式或节点列表")
	}
	return proxy.NewSnapshot(config.Mode, response.Proxies), nil
}

func (c *Client) SelectProxy(ctx context.Context, group, name string) error {
	if group == "." || group == ".." || group == "" || name == "" {
		return errors.New("代理组或节点名称无效")
	}
	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPut, "/proxies/"+url.PathEscape(group), body, nil)
}

func (c *Client) Probe(ctx context.Context, name proxy.Member) int {
	if name == "." || name == ".." || name == "" {
		return 0
	}
	const target = "https://www.gstatic.com/generate_204"
	var out struct{ Delay int }
	path := "/proxies/" + url.PathEscape(string(name)) + "/delay?timeout=5000&url=" + url.QueryEscape(target)
	if err := c.request(ctx, http.MethodGet, path, nil, &out); err != nil {
		return 0
	}
	return out.Delay
}
