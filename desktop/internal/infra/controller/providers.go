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
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

type Provider = model.Provider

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
