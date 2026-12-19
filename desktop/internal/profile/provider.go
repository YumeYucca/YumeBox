// SPDX-License-Identifier: AGPL-3.0-only
package profile

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"strings"
)

// Provider attachments are supplied explicitly by the user. Never open a path
// from a subscription on the host filesystem.
func ProviderPath(name string) (string, error) {
	name = strings.TrimPrefix(strings.TrimSpace(name), "./")
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\x00") || name == "config.yaml" || name == "cache.db" || name == ".cache" || strings.HasSuffix(name, ".mmdb") || strings.HasSuffix(name, ".metadb") || name == "geosite.dat" {
		return "", errors.New("请输入配置中的相对文件路径")
	}
	return name, nil
}
func (p Profile) Attach(name, path string) (Profile, error) {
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
func (p Profile) CheckFiles() error {
	size := 0
	for name, body := range p.Files {
		normalized, err := ProviderPath(name)
		if err != nil || normalized != name || len(body) == 0 || len(body) > MaxSize {
			return errors.New("Provider 文件无效")
		}
		size += len(body)
	}
	if size > 64<<20 || len(p.Files) > 256 {
		return errors.New("每份配置最多可绑定 256 个文件，共 64 MiB")
	}
	return nil
}
