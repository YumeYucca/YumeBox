// SPDX-License-Identifier: AGPL-3.0-only

package kernels

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox/internal/features/settings"
	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type Service struct {
	catalog     ports.KernelCatalog
	assets      string
	core        ports.CoreService
	control     ports.ServiceControl
	preferences *settings.Service
}

func New(catalog ports.KernelCatalog, assets string, core ports.CoreService, control ports.ServiceControl, preferences *settings.Service) *Service {
	return &Service{catalog: catalog, assets: assets, core: core, control: control, preferences: preferences}
}

func (s *Service) Label(id string) string { return s.catalog.Label(s.assets, id) }

func validBranch(id string) bool {
	return id == model.KernelAlpha || id == model.KernelMeta
}

// TunAvailable reports whether the selected official branch supports TUN.
func (s *Service) TunAvailable(id string) bool {
	return validBranch(id)
}

type ServiceAction int

const (
	Install ServiceAction = iota
	Restart
	Uninstall
)

type ServiceResult struct {
	Status      model.ServiceStatus
	Stopped     *model.State
	Uninstalled bool
}

func (s *Service) Status() model.ServiceStatus { return s.control.Status() }

func Managed(state model.State) bool {
	return state.Phase == model.RunningPhase && model.UsesTun(state.Mode)
}

// Keep a working tunnel while authorization is pending. Once the OS has
// removed the service, finish the preference write even if the UI is closing.
func (s *Service) ChangeService(ctx context.Context, action ServiceAction, local model.State) (ServiceResult, error) {
	var result ServiceResult
	var err error
	switch action {
	case Install:
		err = s.control.Install(ctx)
	case Restart:
		err = s.control.Restart(ctx)
	case Uninstall:
		err = s.control.Uninstall(ctx)
	default:
		return result, errors.New("未知的内核服务操作")
	}
	if err == nil {
		if action == Uninstall {
			result.Uninstalled = true
			err = s.preferences.DisableTun()
		}
		if Managed(local) {
			err = errors.Join(err, s.core.Stop())
			state := s.core.Snapshot()
			result.Stopped = &state
		}
	}
	result.Status = s.control.Status()
	return result, err
}

type LaunchFunc func(ctx context.Context, p model.Profile, key string, settings model.Settings) (func(), error)

// Switch changes the selected official Mihomo branch. When running it launches
// or verifies first and rolls back to old when persistence fails.
func (s *Service) Switch(ctx, background context.Context, root string, launch LaunchFunc, old model.Settings, id string, p model.Profile, hasProfile bool, key string, state model.State) (func(), model.Settings, error) {
	next := old
	if !validBranch(id) {
		return nil, next, errors.New("不支持所选内核")
	}
	next.Kernel = id
	var apply func()
	var err error
	running := state.Phase == model.RunningPhase
	if running {
		if p.ID != state.ProfileID {
			return nil, next, errors.New("请先停止当前内核")
		}
		apply, err = launch(ctx, p, key, next)
	} else if hasProfile && (key != "" || !p.Encrypted()) {
		_, err = s.core.Verify(ctx, p, key, next)
	} else {
		_, err = s.catalog.Executable(root, s.assets, id)
	}
	if err != nil {
		return apply, next, err
	}
	if err = s.preferences.SaveKernel(id); err != nil {
		if running {
			undo, recoverErr := launch(background, p, key, old)
			return undo, next, errors.Join(err, recoverErr)
		}
		return nil, next, err
	}
	return apply, next, nil
}
