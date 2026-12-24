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

package profile

import (
	"errors"
	"maps"
	"os"

	"github.com/YumeYucca/YumeBox/desktop/internal/model"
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
