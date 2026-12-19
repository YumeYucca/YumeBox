// SPDX-License-Identifier: AGPL-3.0-only

package controller

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/traffic"
)

// Client talks to one local, preview or remote controller.
type Client struct {
	endpoint string
	secret   string
	client   *http.Client
}

func New(address, secret string) (*Client, error) {
	u, err := url.Parse(strings.TrimSpace(address))
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return nil, errors.New("请输入完整的 HTTP 或 HTTPS 控制器地址，地址中请勿包含密钥")
	}
	secret = strings.TrimSpace(secret)
	if strings.ContainsAny(secret, "\r\n") {
		return nil, errors.New("密钥中包含换行符")
	}
	return &Client{
		endpoint: strings.TrimRight(u.String(), "/"), secret: secret,
		client: &http.Client{
			Timeout: 10 * time.Second,
			// A controller redirect must never carry a bearer token or replay a write.
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c *Client) request(ctx context.Context, method, path string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, c.endpoint+path, bytes.NewReader(body))
	if err != nil {
		return errors.New("控制器地址无效")
	}
	if c.secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.secret)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		var networkError net.Error
		if errors.As(err, &networkError) && networkError.Timeout() {
			return errors.New("连接超时，请检查控制器地址和网络")
		}
		return errors.New("无法连接，请确认控制器已启动并检查地址")
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return errors.New("控制器拒绝访问，请检查密钥和权限")
	case resp.StatusCode < 200 || resp.StatusCode >= 300:
		return fmt.Errorf("控制器返回 HTTP %d", resp.StatusCode)
	}
	if out == nil {
		return nil
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20+1))
	if err != nil || len(data) > 16<<20 || json.Unmarshal(data, out) != nil {
		return errors.New("无法读取控制器响应，请检查接口地址")
	}
	return nil
}

func (c *Client) Endpoint() string { return c.endpoint }

func (c *Client) Reachable(ctx context.Context) bool {
	var version struct{ Version string }
	return c.request(ctx, http.MethodGet, "/version", nil, &version) == nil && version.Version != ""
}

func (c *Client) SetMode(ctx context.Context, mode string) error {
	raw, err := json.Marshal(map[string]string{"mode": mode})
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPatch, "/configs", raw, nil)
}

func (c *Client) Connections(ctx context.Context, out *traffic.Metrics) error {
	return c.request(ctx, http.MethodGet, "/connections", nil, out)
}

func (c *Client) CloseConnection(ctx context.Context, id string) error {
	path := "/connections"
	if id != "" {
		path += "/" + url.PathEscape(id)
	}
	return c.request(ctx, http.MethodDelete, path, nil, nil)
}
