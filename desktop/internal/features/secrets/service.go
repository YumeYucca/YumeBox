// SPDX-License-Identifier: AGPL-3.0-only

package secrets

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/ports"
)

func AgeKey(id string) string { return "age-" + id }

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
