// SPDX-License-Identifier: AGPL-3.0-only

package controller

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"

	"github.com/YumeYucca/YumeBox/internal/proxy"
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
	return c.ProbeURL(ctx, name, "https://www.gstatic.com/generate_204")
}

func (c *Client) ProbeURL(ctx context.Context, name proxy.Member, target string) int {
	if name == "." || name == ".." || name == "" {
		return 0
	}
	var out struct{ Delay int }
	path := "/proxies/" + url.PathEscape(string(name)) + "/delay?timeout=5000&url=" + url.QueryEscape(target)
	if err := c.request(ctx, http.MethodGet, path, nil, &out); err != nil {
		return 0
	}
	return out.Delay
}
