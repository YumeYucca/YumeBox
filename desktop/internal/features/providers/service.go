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

package providers

import (
	"context"
	"errors"
	"fmt"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

const (
	Proxies = "proxies"
	Rules   = "rules"
)

type Service struct{}

func New() *Service { return &Service{} }

// Update refreshes the named providers and returns the refreshed list. A nil
// list means listing failed; the returned error joins update and listing errors.
func (s *Service) Update(ctx context.Context, c ports.ProviderController, kind string, names []string, progress func(done, total int)) ([]model.Provider, error) {
	var failed error
	for i, name := range names {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if progress != nil {
			progress(i+1, len(names))
		}
		if err := c.UpdateProvider(ctx, kind, name); err != nil {
			failed = errors.Join(failed, fmt.Errorf("%s · %w", name, err))
		}
	}
	list, err := c.Providers(ctx, kind)
	if err != nil {
		return nil, errors.Join(failed, err)
	}
	if list == nil {
		list = []model.Provider{}
	}
	for i := range list {
		list[i].Kind = kind
	}
	return list, failed
}
