// SPDX-License-Identifier: AGPL-3.0-only

package secrets

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"

	"github.com/YumeYucca/YumeBox/internal/ports"
)

// ControllerKey uses a separate key for each controller origin/path. Editing
// the address must not forward a previously retrieved credential elsewhere.
func ControllerKey(endpoint string) string {
	return fmt.Sprintf("controller-%x", sha256.Sum256([]byte(endpoint)))
}

func AgeKey(id string) string { return "age-" + id }

type Service struct{ store ports.SecretStore }

func New(store ports.SecretStore) *Service { return &Service{store: store} }

func (s *Service) Set(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if value == "" {
		return errors.New("密钥为空")
	}
	if err := s.store.Set(key, []byte(value)); err != nil {
		return err
	}
	return ctx.Err()
}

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

func (s *Service) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.store.Delete(key); err != nil {
		return err
	}
	return ctx.Err()
}
