// SPDX-License-Identifier: AGPL-3.0-only

package mygo

import (
	"errors"

	mg "github.com/egoist/mygo"

	"github.com/YumeYucca/YumeBox/internal/ports"
)

const vaultService = "com.github.yumeyucca.yumebox"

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
	return vaultError(mg.Secrets.Service(vaultService).Delete(key))
}

type System struct{}

func (System) SetOpenAtLogin(enable bool) error { return mg.App.SetOpenAtLogin(enable) }

var (
	_ ports.SecretStore       = Vault{}
	_ ports.SystemIntegration = System{}
)
