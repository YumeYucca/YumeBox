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

// Package ports holds the interfaces consumed by features and the UI and
// implemented by infrastructure adapters or feature services.
package ports

import (
	"context"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
)

type TrafficStore interface {
	RecordTraffic(source string, up, down int64) error
	History(source string, days int) ([]model.Usage, error)
}

// Store is the aggregate persistence port used by the workspace.
type Store interface {
	SettingsStore
	ProfileStore
	TrafficStore
	RootDir() string
	Close() error
}

type SettingsStore interface {
	LoadSettings() (model.Settings, error)
	SaveSettings(previous, next model.Settings) error
}

type ProfileStore interface {
	LoadProfiles() (model.Library, error)
	SaveProfiles(previous, next model.Library) error
	LoadSelections(profile string) (map[[32]byte][32]byte, error)
	SaveSelection(profile string, group, member [32]byte) error
}

type SecretStore interface {
	Get(key string) ([]byte, error)
	Set(key string, value []byte) error
	Delete(key string) error
}

type SecretService interface {
	Get(ctx context.Context, key string) (string, error)
	Set(ctx context.Context, key, value string) error
	Delete(ctx context.Context, key string) error
}

type SystemIntegration interface {
	SetOpenAtLogin(enable bool) error
}

type HostNetwork interface {
	ApplyProxy(ctx context.Context, ports model.ProxyPorts, options model.SystemProxySettings) error
	RestoreProxy(ctx context.Context) error
	ProxyPending() bool
}

type ProviderController interface {
	Providers(ctx context.Context, kind string) ([]model.Provider, error)
	UpdateProvider(ctx context.Context, kind, name string) error
}

type KernelCatalog interface {
	Label(root, assets, id string) string
	List(root, assets string) []model.KernelInfo
	Download(ctx context.Context, root, id string, progress func(model.KernelProgress)) (string, error)
	Import(root, id, source string) error
	Remove(root, id string) error
}

type ConfigCompiler interface {
	Compile(ctx context.Context, p model.Profile, key string, settings model.Settings, inspection *model.Inspection) (model.CoreSpec, error)
	Inspect(ctx context.Context, p model.Profile, key string, settings model.Settings) (model.Inspection, error)
	Prefetch(ctx context.Context, p model.Profile, progress func(int, int)) (model.ProviderReport, error)
}

type Process interface {
	Alive() bool
	ProxyPorts(ctx context.Context, state model.State) (model.ProxyPorts, error)
	Reload(ctx context.Context, raw []byte) error
	Stop() error
}

// ManagedProcess is a kernel owned by the privileged service.
type ManagedProcess interface {
	Process
	Managed()
}

type Supervisor interface {
	Launch(ctx context.Context, spec model.CoreSpec, onExit func(Process)) (Process, error)
}

// KernelSupervisor prepares the target host before the current core is stopped.
type KernelSupervisor interface {
	Supervisor
	Prepare(context.Context, model.CoreSpec) error
}

// ServiceControl manages the optional privileged kernel service. The UI uses
// it to report installation state and to request the elevation workflow;
// CoreService launches privileged (TUN) kernels through the same service
// behind a routing Supervisor.
type ServiceControl interface {
	Status() model.ServiceStatus
	Install(ctx context.Context) error
	Restart(ctx context.Context) error
	Uninstall(ctx context.Context) error
}

// CoreService is the kernel lifecycle surface consumed by the UI and features.
type CoreService interface {
	Start(ctx context.Context, p model.Profile, key string, cfg model.Settings) (model.State, error)
	SetSystemProxy(ctx context.Context, enabled bool, options model.SystemProxySettings) (model.State, error)
	Verify(ctx context.Context, p model.Profile, key string, cfg model.Settings) error
	Stop() error
	Snapshot() model.State
	Inspect(ctx context.Context, p model.Profile, key string, cfg model.Settings) (model.Inspection, error)
	Prefetch(ctx context.Context, p model.Profile, progress func(int, int)) (model.ProviderReport, error)
	Events() []model.Event
}
