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

	"github.com/YumeYucca/YumeBox/desktop/internal/features/connectivity"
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
	_, err := c.SelectProxyConfirmed(ctx, group, name)
	return err
}

// Mihomo acknowledges a completed selection with 204. Other successful
// responses (including 202) require a read before updating the UI.
func (c *Client) SelectProxyConfirmed(ctx context.Context, group, name string) (bool, error) {
	if group == "." || group == ".." || group == "" || name == "" {
		return false, errors.New("代理组或节点名称无效")
	}
	body, err := json.Marshal(map[string]string{"name": name})
	if err != nil {
		return false, err
	}
	var status writeStatus
	err = c.request(ctx, http.MethodPut, "/proxies/"+url.PathEscape(group), body, &status)
	return status == http.StatusNoContent, err
}

func (c *Client) Probe(ctx context.Context, name proxy.Member) int {
	return c.probeURL(ctx, name, "https://www.gstatic.com/generate_204")
}

// ProbeService asks the selected outbound to measure a built-in dashboard target.
func (c *Client) ProbeService(ctx context.Context, name proxy.Member, index int) int {
	if index < 0 || index >= len(connectivity.Services) {
		return 0
	}
	return c.probeURL(ctx, name, connectivity.Services[index].URL)
}

func (c *Client) probeURL(ctx context.Context, name proxy.Member, target string) int {
	if name == "." || name == ".." || name == "" {
		return 0
	}
	if c.probeSlots != nil {
		select {
		case c.probeSlots <- struct{}{}:
			defer func() { <-c.probeSlots }()
		case <-ctx.Done():
			return 0
		}
	}
	var out struct{ Delay int }
	path := "/proxies/" + url.PathEscape(string(name)) + "/delay?timeout=5000&url=" + url.QueryEscape(target)
	if err := c.request(ctx, http.MethodGet, path, nil, &out); err != nil {
		return 0
	}
	return out.Delay
}
