// SPDX-License-Identifier: AGPL-3.0-only

package kernels

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type Service struct {
	catalog ports.KernelCatalog
	assets  string
}

func New(catalog ports.KernelCatalog, assets string) *Service {
	return &Service{catalog: catalog, assets: assets}
}

func (s *Service) Label(id string) string { return s.catalog.Label(s.assets, id) }

func validBranch(id string) bool {
	return id == model.KernelAlpha || id == model.KernelMeta
}

// TunAvailable reports whether the selected official branch supports TUN.
func (s *Service) TunAvailable(id string) bool {
	return validBranch(id)
}

type LaunchFunc func(ctx context.Context, p model.Profile, key string, settings model.Settings, preview bool) (func(), error)

// Switch changes the selected official Mihomo branch. When running it launches
// or verifies first and rolls back to old when persistence fails.
func (s *Service) Switch(ctx, background context.Context, root string, store ports.SettingsStore, core ports.CoreService, launch LaunchFunc, old model.Settings, id string, p model.Profile, hasProfile bool, key string, state model.State, running bool) (func(), model.Settings, error) {
	next := old
	if !validBranch(id) {
		return nil, next, errors.New("不支持所选内核")
	}
	next.Kernel = id
	var apply func()
	var err error
	if running {
		if !hasProfile || p.ID != state.ProfileID {
			return nil, next, errors.New("请先停止当前内核")
		}
		apply, err = launch(ctx, p, key, next, state.Preview)
	} else if hasProfile && (key != "" || !p.Encrypted()) {
		_, err = core.Verify(ctx, p, key, next)
	} else {
		_, err = s.catalog.Executable(root, s.assets, id)
	}
	if err != nil {
		return apply, next, err
	}
	if err = store.SaveSettings(next); err != nil {
		if running {
			undo, recoverErr := launch(background, p, key, old, state.Preview)
			return undo, next, errors.Join(err, recoverErr)
		}
		return nil, next, err
	}
	return apply, next, nil
}
