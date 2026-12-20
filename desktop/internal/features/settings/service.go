// SPDX-License-Identifier: AGPL-3.0-only

package settings

import (
	"context"
	"errors"
	"strconv"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type Service struct {
	store  ports.SettingsStore
	system ports.SystemIntegration
}

func New(store ports.SettingsStore, system ports.SystemIntegration) *Service {
	return &Service{store: store, system: system}
}

func ParsePort(raw string) (int, error) {
	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("端口范围为 1–65535")
	}
	return port, nil
}

func ParseMTU(raw string) (int, error) {
	size, err := strconv.Atoi(raw)
	if err != nil || size < 1280 || size > 9000 {
		return 0, errors.New("TUN MTU 范围为 1280–9000")
	}
	return size, nil
}

// Save persists next settings and rolls the login item back to currentLogin
// when persistence fails.
func (s *Service) Save(ctx context.Context, next model.Settings, currentLogin, openAtLogin bool) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if currentLogin != openAtLogin {
		if err := s.system.SetOpenAtLogin(openAtLogin); err != nil {
			return err
		}
	}
	if err := s.store.SaveSettings(next); err != nil {
		if currentLogin != openAtLogin {
			_ = s.system.SetOpenAtLogin(currentLogin)
		}
		return err
	}
	return nil
}
