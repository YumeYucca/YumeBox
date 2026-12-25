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

package secrets

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

func AgeKey(id string) string { return "age-" + id }

func ControllerSecretKey(endpoint string) string {
	sum := sha256.Sum256([]byte(endpoint))
	return "controller-" + hex.EncodeToString(sum[:16])
}

type Service struct{ store ports.SecretStore }

func New(store ports.SecretStore) *Service { return &Service{store: store} }

func (s *Service) Get(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	raw, err := s.store.Get(key)
	if err != nil {
		return "", err
	}
	value := string(raw)
	clear(raw)
	return value, ctx.Err()
}

func (s *Service) Set(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	raw := []byte(value)
	defer clear(raw)
	return s.store.Set(key, raw)
}

func (s *Service) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return s.store.Delete(key)
}
