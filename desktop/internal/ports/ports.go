// SPDX-License-Identifier: AGPL-3.0-only

// Package ports holds the interfaces consumed by features and the UI and
// implemented by infrastructure adapters or feature services.
package ports

import (
	"context"

	"github.com/YumeYucca/YumeBox/internal/model"
)

// StateStore is the temporary generic key/value access still used by the UI
// during migration. New code should use the typed repositories below.
type StateStore interface {
	Load(key string, target any) error
	Save(key string, value any) error
}

type TrafficStore interface {
	RecordTraffic(source string, up, down int64) error
	History(source string, days int) ([]model.Usage, error)
}

type RestoreStore interface {
	LoadRestoreSnapshot() (model.Bundle, error)
	Commit(ctx context.Context, state model.RestoreState) error
}

// Store is the aggregate persistence port used by the workspace.
type Store interface {
	StateStore
	SettingsStore
	ProfileStore
	BackendStore
	TrafficStore
	RestoreStore
	RootDir() string
	Close() error
}

type SettingsStore interface {
	LoadSettings() (model.Settings, error)
	SaveSettings(model.Settings) error
}

type ProfileStore interface {
	LoadProfiles() (model.Library, error)
	SaveProfiles(model.Library) error
}

type BackendStore interface {
	LoadBackends() ([]model.Backend, error)
	SaveBackends([]model.Backend) error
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
	ApplyProxy(ctx context.Context, port int) error
	RestoreProxy(ctx context.Context) error
	ProxyPending() bool
}

type ProviderController interface {
	Providers(ctx context.Context, kind string) ([]model.Provider, error)
	UpdateProvider(ctx context.Context, kind, name string) error
}

type KernelCatalog interface {
	Label(assets, id string) string
	Executable(root, assets, id string) (string, error)
}

type ConfigCompiler interface {
	Compile(ctx context.Context, p model.Profile, key string, settings model.Settings, inspection *model.Inspection) (model.CoreSpec, error)
	Inspect(ctx context.Context, p model.Profile, key string, settings model.Settings) (model.Inspection, error)
	Prefetch(ctx context.Context, p model.Profile, progress func(int, int)) (model.ProviderReport, error)
}

type Process interface {
	Alive() bool
	Reload(ctx context.Context, raw []byte) error
	Stop() error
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
	Uninstall(ctx context.Context) error
	Restart(ctx context.Context) error
}

// CoreService is the kernel lifecycle surface consumed by the UI and features.
type CoreService interface {
	Start(ctx context.Context, p model.Profile, key string, cfg model.Settings) (model.State, error)
	SetSystemProxy(ctx context.Context, enabled bool) (model.State, error)
	Verify(ctx context.Context, p model.Profile, key string, cfg model.Settings) (string, error)
	Stop() error
	Snapshot() model.State
	Inspect(ctx context.Context, p model.Profile, key string, cfg model.Settings) (model.Inspection, error)
	Prefetch(ctx context.Context, p model.Profile, progress func(int, int)) (model.ProviderReport, error)
	Events() []model.Event
}
