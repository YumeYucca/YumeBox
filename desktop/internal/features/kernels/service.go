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

package kernels

import (
	"context"
	"errors"

	"github.com/YumeYucca/YumeBox/desktop/internal/features/settings"
	"github.com/YumeYucca/YumeBox/desktop/internal/model"
	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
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
