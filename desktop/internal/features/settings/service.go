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

package settings

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

type Service struct {
	mu       sync.Mutex
	store    ports.SettingsStore
	system   ports.SystemIntegration
	saved    model.Settings
	revision uint64
	login    bool
}

func New(store ports.SettingsStore, system ports.SystemIntegration, saved model.Settings) *Service {
	return &Service{store: store, system: system, saved: saved, login: saved.OpenAtLogin}
}

// The OS may have changed the login item while the app was closed.
func (s *Service) ObserveLogin(enabled bool) {
	s.mu.Lock()
	s.login = enabled
	s.mu.Unlock()
}

func ParsePort(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return model.Defaults().Port, nil
	}
	port, err := strconv.Atoi(raw)
	if err != nil || port < 1 || port > 65535 {
		return 0, errors.New("端口范围为 1–65535")
	}
	return port, nil
}

func ParseMTU(raw string) (int, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	size, err := strconv.Atoi(raw)
	if err != nil || size < 1280 || size > 9000 {
		return 0, errors.New("TUN MTU 范围为 1280–9000")
	}
	return size, nil
}

func (s *Service) commit(next model.Settings) error {
	if next == s.saved {
		return nil
	}
	if err := s.store.SaveSettings(s.saved, next); err != nil {
		return err
	}
	s.saved = next
	return nil
}

// Form workers may acquire the lock out of order. Runtime selections are
// committed separately by the worker that confirmed the change.
func (s *Service) Save(ctx context.Context, revision uint64, next model.Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if revision < s.revision {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	next.Network, next.RoutingMode = s.saved.Network, s.saved.RoutingMode
	next.OverrideLibrary = s.saved.OverrideLibrary
	if next.OpenAtLogin == s.login {
		if err := s.commit(next); err != nil {
			return err
		}
		s.revision = revision
		return nil
	}
	if err := s.system.SetOpenAtLogin(next.OpenAtLogin); err != nil {
		return err
	}
	if err := s.commit(next); err != nil {
		return errors.Join(err, s.system.SetOpenAtLogin(s.login))
	}
	s.login = next.OpenAtLogin
	s.revision = revision
	return nil
}

func (s *Service) updateRuntime(change func(*model.Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := s.saved
	change(&next)
	return s.commit(next)
}

func (s *Service) SaveNetwork(mode string) error {
	return s.updateRuntime(func(next *model.Settings) { next.Network = mode })
}

func (s *Service) DisableTun() error {
	return s.updateRuntime(func(next *model.Settings) {
		next.Network = model.WithoutTun(next.Network)
		next.Overrides.Tun = true
	})
}

func (s *Service) SaveRoutingMode(mode string) error {
	return s.updateRuntime(func(next *model.Settings) { next.RoutingMode = mode })
}

func (s *Service) SaveOverrideLibrary(library *model.OverrideLibrary) error {
	return s.updateRuntime(func(next *model.Settings) { next.OverrideLibrary = library })
}
