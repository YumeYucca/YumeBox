// SPDX-License-Identifier: AGPL-3.0-only

package kernels

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/YumeYucca/YumeBox/internal/ports"
)

type Service struct {
	catalog ports.KernelCatalog
	assets  string
	core    ports.CoreService
	control ports.ServiceControl
}

func New(catalog ports.KernelCatalog, assets string, core ports.CoreService, control ports.ServiceControl) *Service {
	return &Service{catalog: catalog, assets: assets, core: core, control: control}
}

func (s *Service) Label() string { return s.catalog.Label(s.assets) }

type ServiceResult struct {
	Status  model.ServiceStatus
	Stopped *model.State
}

func (s *Service) Status() model.ServiceStatus { return s.control.Status() }

func Managed(state model.State) bool {
	return state.Phase == model.RunningPhase && model.UsesTun(state.Mode)
}

// Keep a working tunnel while authorization is pending.
func (s *Service) Install(ctx context.Context, local model.State) (ServiceResult, error) {
	var result ServiceResult
	err := s.control.Install(ctx)
	if err == nil && Managed(local) {
		err = s.core.Stop()
		state := s.core.Snapshot()
		result.Stopped = &state
	}
	result.Status = s.control.Status()
	return result, err
}
