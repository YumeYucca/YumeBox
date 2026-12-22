// SPDX-License-Identifier: AGPL-3.0-only

package settings

import (
	"context"
	"errors"
	"strconv"
	"sync"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type Repository interface {
	ports.SettingsStore
	ports.RestoreStore
}

type Service struct {
	mu             sync.Mutex
	restoreVersion uint64
	store          Repository
	system         ports.SystemIntegration
}

func New(store Repository, system ports.SystemIntegration) *Service {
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

// Network and kernel changes are committed by the worker that confirmed them.
// A delayed form save must not replay an older copy of either field.
func (s *Service) Save(ctx context.Context, version uint64, next model.Settings, currentLogin, openAtLogin bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version != s.restoreVersion {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	current, err := s.store.LoadSettings()
	if err != nil {
		return err
	}
	next.Network, next.Kernel = current.Network, current.Kernel
	if currentLogin != openAtLogin {
		if err := s.system.SetOpenAtLogin(openAtLogin); err != nil {
			return err
		}
	}
	if next == current {
		return nil
	}
	if err := s.store.SaveSettings(next); err != nil {
		if currentLogin != openAtLogin {
			_ = s.system.SetOpenAtLogin(currentLogin)
		}
		return err
	}
	return nil
}

func (s *Service) updateRuntime(change func(*model.Settings)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	current, err := s.store.LoadSettings()
	if err != nil {
		return err
	}
	next := current
	change(&next)
	if next == current {
		return nil
	}
	return s.store.SaveSettings(next)
}

func (s *Service) SaveNetwork(mode string) error {
	return s.updateRuntime(func(next *model.Settings) { next.Network = mode })
}

func (s *Service) DisableTun() error {
	return s.updateRuntime(func(next *model.Settings) {
		next.Network = model.WithoutTun(next.Network)
	})
}

func (s *Service) SaveKernel(id string) error {
	return s.updateRuntime(func(next *model.Settings) { next.Kernel = id })
}

// Invalidate the old form even if the window closes before the UI receives
// the restored state. Commit also saves the previous library for undo.
func (s *Service) Restore(ctx context.Context, state model.RestoreState) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Commit(ctx, state); err != nil {
		return 0, err
	}
	s.restoreVersion++
	return s.restoreVersion, nil
}
