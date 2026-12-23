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

func (s *Service) Label() string { return s.catalog.Label(s.assets) }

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

// Keep a working tunnel while authorization is pending. After an uninstall
// persist the change even if the window closed during elevation.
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
