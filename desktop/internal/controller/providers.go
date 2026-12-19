// SPDX-License-Identifier: AGPL-3.0-only

package controller

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
)

type Provider struct {
	Name, VehicleType, UpdatedAt string
	Proxies                      []json.RawMessage
	RuleCount                    int
}

func (c *Client) Providers(ctx context.Context, kind string) ([]Provider, error) {
	var response struct{ Providers map[string]Provider }
	if err := c.request(ctx, http.MethodGet, "/providers/"+kind, nil, &response); err != nil {
		return nil, err
	}
	var list []Provider
	for name, p := range response.Providers {
		if name == "" || name == "." || name == ".." || strings.EqualFold(p.VehicleType, "compatible") {
			continue
		}
		p.Name = name
		list = append(list, p)
	}
	slices.SortFunc(list, func(a, b Provider) int { return strings.Compare(a.Name, b.Name) })
	return list, nil
}

func (c *Client) UpdateProvider(ctx context.Context, kind, name string) error {
	return c.request(ctx, http.MethodPut, "/providers/"+kind+"/"+url.PathEscape(name), nil, nil)
}
