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

package mygo

import (
	"errors"

	mg "github.com/egoist/mygo"

	"github.com/YumeYucca/YumeBox/desktop/internal/ports"
)

const vaultService = "com.github.yumeyucca.yumebox"

// Both mygo dev and mygo build populate the package version.
func BuildLabel() string {
	if mg.IsDev() || !mg.App.IsPackaged() {
		return "Development"
	}
	return "Release " + mg.App.Version()
}

type Vault struct{}

func vaultError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, mg.ErrSecretNotFound) {
		return errors.New("密钥环中没有此项")
	}
	return errors.New("系统密钥环不可用或已取消，可手动输入供本次会话使用")
}

func (Vault) Get(key string) ([]byte, error) {
	raw, err := mg.Secrets.Service(vaultService).Get(key)
	return raw, vaultError(err)
}

func (Vault) Set(key string, value []byte) error {
	return vaultError(mg.Secrets.Service(vaultService).Set(key, value))
}

func (Vault) Delete(key string) error {
	err := mg.Secrets.Service(vaultService).Delete(key)
	if errors.Is(err, mg.ErrSecretNotFound) {
		return nil
	}
	return vaultError(err)
}

type System struct{}

func (System) SetOpenAtLogin(enable bool) error { return mg.App.SetOpenAtLogin(enable) }

var (
	_ ports.SecretStore       = Vault{}
	_ ports.SystemIntegration = System{}
)
