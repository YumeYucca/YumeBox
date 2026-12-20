// SPDX-License-Identifier: AGPL-3.0-only
package profile

import (
	"errors"
	"maps"
	"os"

	"github.com/YumeYucca/YumeBox/internal/model"
)

func ProviderPath(name string) (string, error) { return model.ProviderPath(name) }

// Attach supplies a provider attachment explicitly chosen by the user.
func Attach(p model.Profile, name, path string) (model.Profile, error) {
	name, err := ProviderPath(name)
	if err != nil {
		return p, err
	}
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	stat, err := f.Stat()
	if err != nil || !stat.Mode().IsRegular() {
		return p, errors.New("请选择普通文件")
	}
	data, err := Read(f)
	if err != nil {
		return p, err
	}
	p.Files = maps.Clone(p.Files)
	if p.Files == nil {
		p.Files = map[string][]byte{}
	}
	p.Files[name] = data
	return p, p.CheckFiles()
}
