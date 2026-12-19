// SPDX-License-Identifier: AGPL-3.0-only
// Package backup implements the portable profile subset of Android BackupPayload v1.
package backup

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/automation"
	"github.com/YumeYucca/YumeBox-Desktop/internal/profile"
	"github.com/google/uuid"
	"go.yaml.in/yaml/v3"
)

const appID = "com.github.yumeyucca.yumebox"
const metadataFile = "files/overrides/metadata.yaml"
const maxTotal = 192 << 20
const hour = 3600000

var validID = regexp.MustCompile("^[a-zA-Z0-9_-]{1,128}$")

type imported struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	Type      string `json:"type"`
	Source    string `json:"source"`
	Interval  int64  `json:"interval"`
	Upload    int64  `json:"upload"`
	Download  int64  `json:"download"`
	Total     int64  `json:"total"`
	Expire    int64  `json:"expire"`
	CreatedAt int64  `json:"createdAt"`
}
type payload struct {
	App      *Appearance        `json:"appSettings,omitempty"`
	Display  *Display           `json:"proxyDisplaySettings,omitempty"`
	Remote   *remoteController  `json:"remoteController,omitempty"`
	Wifi     *automation.Policy `json:"networkSettings,omitempty"`
	Profiles struct {
		Imported []imported `json:"imported"`
		Order    []string   `json:"profileOrder"`
	} `json:"profiles"`
	Service struct {
		Active string `json:"activeProfile,omitempty"`
	} `json:"service"`
}
type config struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`
	Ext  string `yaml:"contentType"`
}
type binding struct {
	Profile  string   `yaml:"profileId"`
	IDs      []string `yaml:"overrideIds"`
	Disabled []string `yaml:"disabledOverrideIds"`
}
type index struct {
	Configs map[string]config  `yaml:"configs"`
	Chains  map[string]binding `yaml:"profileChains"`
}
type Builtins map[string]profile.Override

// Export stages a private archive on the destination filesystem. The archive
// never includes AGE keys, sessions, local paths to executables, or traffic.
func Export(dest string, library profile.Library) error {
	return ExportBundle(dest, Bundle{Library: library})
}
func ExportBundle(dest string, b Bundle) error {
	library := b.Library
	if err := library.Validate(); err != nil {
		return err
	}
	if len(library.Profiles) == 0 && b.Appearance == nil && b.Desktop == nil && b.SubData == nil {
		return errors.New("没有可备份的配置")
	}
	file, err := os.CreateTemp(filepath.Dir(dest), ".yumebox-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if err = write(file, b); err != nil {
		return err
	}
	if err = file.Sync(); err != nil {
		return err
	}
	if err = file.Close(); err != nil {
		return err
	}
	return os.Rename(file.Name(), dest)
}
func write(w io.Writer, b Bundle) error {
	library := b.Library
	z := zip.NewWriter(w)
	total := 0
	put := func(name string, data []byte) error {
		total += len(data)
		if total > maxTotal || len(data) > profile.MaxSize {
			return errors.New("备份超出大小限制")
		}
		entry, err := z.Create(name)
		if err != nil {
			return err
		}
		_, err = entry.Write(data)
		return err
	}
	body := payload{App: b.Appearance, Display: b.Display}
	body.Profiles.Imported = []imported{}
	body.Profiles.Order = []string{}
	includes := []string{"profiles", "overrides"}
	if b.Desktop != nil {
		if err := b.Desktop.validate(); err != nil {
			return err
		}
		raw, err := json.Marshal(b.Desktop)
		if err != nil {
			return err
		}
		if err := put(desktopFile, raw); err != nil {
			return err
		}
	}
	if b.SubData != nil {
		includes = append(includes, "substore_data")
		if err := put(subMarker, []byte("1")); err != nil {
			return err
		}
		for name, content := range b.SubData {
			if !validSubPath(name) {
				return errors.New("无效 Sub-Store 文件名")
			}
			if err := put(subDir+name, content); err != nil {
				return err
			}
		}
	}
	if body.App != nil {
		includes = append(includes, "appSettings")
	}
	if body.Display != nil {
		includes = append(includes, "proxyDisplaySettings")
	}
	if b.Wifi != nil {
		policy := *b.Wifi
		policy.Enabled = false
		if err := policy.Validate(); err != nil {
			return err
		}
		if policy.Rules == nil {
			policy.Rules = []automation.Rule{}
		}
		body.Wifi = &policy
		includes = append(includes, "networkSettings")
	}
	if len(b.Wallpaper) > 0 {
		if err := checkImage(b.Wallpaper); err != nil {
			return err
		}
		if err := put(wallpaperFile, b.Wallpaper); err != nil {
			return err
		}
		includes = append(includes, "moeWallpaper")
	}
	if b.Backends != nil {
		body.Remote = &remoteController{Backends: []androidBackend{}}
		for _, v := range *b.Backends {
			if item, err := v.android(); err == nil {
				body.Remote.Backends = append(body.Remote.Backends, item)
			}
		}
		includes = append(includes, "remoteController")
	}
	manifest, _ := json.Marshal(map[string]any{"formatVersion": 1, "appId": appID, "createdAt": time.Now().UnixMilli(), "plaintext": true, "includes": includes})
	if err := put("manifest.json", manifest); err != nil {
		return err
	}
	body.Service.Active = library.Active
	idx := index{Configs: map[string]config{}, Chains: map[string]binding{}}
	written := map[string]string{}
	for _, p := range library.Profiles {
		kind := "File"
		if p.Remote() {
			kind = "Url"
		}
		if p.AndroidType == "External" {
			kind = "External"
		}
		body.Profiles.Imported = append(body.Profiles.Imported, imported{p.ID, p.Name, kind, p.Source, p.Interval / hour, p.Upload, p.Download, p.Total, p.Expire, p.CreatedAt})
		body.Profiles.Order = append(body.Profiles.Order, p.ID)
		if err := put("files/imported/"+p.ID+"/config.yaml", p.Content); err != nil {
			return err
		}
		for name, body := range p.Files {
			if err := put("files/imported/"+p.ID+"/"+name, body); err != nil {
				return err
			}
		}
		chain := binding{Profile: p.ID}
		for _, o := range p.Overrides {
			if !validID.MatchString(o.ID) || (o.Ext != "yaml" && o.Ext != "js") {
				return errors.New("覆写标识或格式无效")
			}
			id := o.ID
			// An edited clone can share the original's id. Give divergent copies an independent file.
			if prev, exists := idx.Configs[id]; exists && (written[id] != o.Text || prev.Name != o.Name || prev.Ext != o.Ext) || strings.HasPrefix(id, "builtin-") || slices.Contains(chain.IDs, id) {
				id = "cfg-" + uuid.NewString()
			}
			if _, exists := idx.Configs[id]; !exists {
				idx.Configs[id] = config{id, o.Name, o.Ext}
				written[id] = o.Text
				if err := put("files/overrides/configs/"+id+"."+o.Ext, []byte(o.Text)); err != nil {
					return err
				}
			}
			chain.IDs = append(chain.IDs, id)
			if o.Disabled {
				chain.Disabled = append(chain.Disabled, id)
			}
		}
		if len(chain.IDs) > 0 {
			idx.Chains[p.ID] = chain
		}
	}
	data, err := yaml.Marshal(idx)
	if err != nil {
		return err
	}
	if err = put(metadataFile, data); err != nil {
		return err
	}
	data, err = json.Marshal(body)
	if err != nil {
		return err
	}
	if err = put("payload.json", data); err != nil {
		return err
	}
	return z.Close()
}

// Read validates names and expanded sizes, and never extracts arbitrary files.
func Read(path string, builtin Builtins) (profile.Library, error) {
	bundle, err := ReadBundle(path, builtin)
	return bundle.Library, err
}
func ReadBundle(path string, builtin Builtins) (Bundle, error) {
	var lib Bundle
	z, err := zip.OpenReader(path)
	if err != nil {
		return lib, err
	}
	defer z.Close()
	if len(z.File) > 10000 {
		return lib, errors.New("备份文件过多")
	}
	files := map[string]*zip.File{}
	for _, f := range z.File {
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:") || files[name] != nil || f.Mode()&fs.ModeSymlink != 0 {
			return lib, errors.New("备份中含有非法路径或重复文件")
		}
		if !f.FileInfo().IsDir() {
			files[name] = f
		}
	}
	left := int64(maxTotal)
	read := func(name string) ([]byte, error) {
		f := files[name]
		if f == nil {
			return nil, fmt.Errorf("缺少 %s", name)
		}
		if f.UncompressedSize64 > uint64(min(left, profile.MaxSize)) {
			return nil, errors.New("备份超出大小限制")
		}
		r, err := f.Open()
		if err != nil {
			return nil, err
		}
		defer r.Close()
		data, err := io.ReadAll(io.LimitReader(r, int64(f.UncompressedSize64)+1))
		if err != nil {
			return nil, err
		}
		left -= int64(len(data))
		return data, nil
	}
	data, err := read("manifest.json")
	if err != nil {
		return lib, err
	}
	manifest := struct {
		AppID         string
		FormatVersion int
		Plaintext     bool
	}{FormatVersion: 1, Plaintext: true}
	if json.Unmarshal(data, &manifest) != nil || manifest.FormatVersion != 1 || !manifest.Plaintext || (manifest.AppID != appID && manifest.AppID != "com.github.yumelira.yumebox") {
		return lib, errors.New("备份版本或应用标识不匹配")
	}
	data, err = read("payload.json")
	if err != nil {
		return lib, err
	}
	var body payload
	if err = json.Unmarshal(data, &body); err != nil {
		return lib, err
	}
	lib.Appearance, lib.Display, lib.Wifi = body.App, body.Display, body.Wifi
	if files[desktopFile] != nil {
		raw, err := read(desktopFile)
		if err != nil {
			return lib, err
		}
		var desktop Desktop
		if err := json.Unmarshal(raw, &desktop); err != nil {
			return lib, err
		}
		if err := desktop.validate(); err != nil {
			return lib, err
		}
		lib.Desktop = &desktop
	}
	if files[subMarker] != nil {
		lib.SubData = map[string][]byte{}
	}
	for name := range files {
		if !strings.HasPrefix(name, subDir) {
			continue
		}
		rel := strings.TrimPrefix(name, subDir)
		if !validSubPath(rel) {
			return lib, errors.New("无效 Sub-Store 文件名")
		}
		if lib.SubData == nil {
			lib.SubData = map[string][]byte{}
		}
		if lib.SubData[rel], err = read(name); err != nil {
			return lib, err
		}
	}
	if lib.Wifi != nil {
		lib.Wifi.Enabled = false
		if err := lib.Wifi.Validate(); err != nil {
			return lib, err
		}
	}
	if files[wallpaperFile] != nil {
		lib.Wallpaper, err = read(wallpaperFile)
		if err != nil {
			return lib, err
		}
		if err := checkImage(lib.Wallpaper); err != nil {
			return lib, err
		}
	}
	if body.Remote != nil {
		list := []Backend{}
		ids := map[string]bool{}
		for _, entry := range body.Remote.Backends {
			v, err := entry.desktop()
			if err != nil {
				return lib, err
			}
			if ids[v.ID] || len(list) >= 512 {
				return lib, errors.New("后端标识重复或数量过多")
			}
			ids[v.ID] = true
			list = append(list, v)
		}
		lib.Backends = &list
	}
	var idx index
	if files[metadataFile] != nil {
		data, err = read(metadataFile)
		if err != nil {
			return lib, err
		}
		if err = yaml.Unmarshal(data, &idx); err != nil {
			return lib, errors.New("覆写索引格式错误")
		}
	}
	entries := map[string]profile.Profile{}
	order := slices.Clone(body.Profiles.Order)
	for _, item := range body.Profiles.Imported {
		if uuid.Validate(item.UUID) != nil || entries[item.UUID].ID != "" || item.Interval < 0 || item.Interval > 2147483647 {
			return lib, errors.New("配置标识、更新周期无效或重复")
		}
		if item.Type != "File" && item.Type != "Url" && item.Type != "External" {
			return lib, errors.New("未知配置类型")
		}
		data, err = read("files/imported/" + item.UUID + "/config.yaml")
		if err != nil {
			return lib, err
		}
		if len(bytes.TrimSpace(data)) == 0 {
			return lib, errors.New("配置文件为空")
		}
		p := profile.Profile{ID: item.UUID, Name: item.Name, AndroidType: item.Type, Source: item.Source, Interval: item.Interval * hour, CreatedAt: item.CreatedAt, UpdatedAt: time.Now().UnixMilli(), Upload: item.Upload, Download: item.Download, Total: item.Total, Expire: item.Expire, Content: data}
		prefix := "files/imported/" + p.ID + "/"
		for file := range files {
			name, belongs := strings.CutPrefix(file, prefix)
			if !belongs || name == "config.yaml" {
				continue
			}
			if name == "cache.db" || name == ".cache" || strings.HasSuffix(name, ".mmdb") || strings.HasSuffix(name, ".metadb") || name == "geosite.dat" {
				continue
			}
			if _, err = profile.ProviderPath(name); err != nil {
				return lib, err
			}
			if p.Files == nil {
				p.Files = map[string][]byte{}
			}
			p.Files[name], err = read(file)
			if err != nil {
				return lib, err
			}
		}
		if err = p.CheckFiles(); err != nil {
			return lib, err
		}
		chain := idx.Chains[p.ID]
		if len(chain.IDs) > 512 {
			return lib, errors.New("覆写数量过多")
		}
		for _, id := range chain.IDs {
			if !validID.MatchString(id) {
				return lib, errors.New("非法覆写标识")
			}
			o, ok := builtin[id]
			if !ok {
				meta := idx.Configs[id]
				if meta.Ext == "" {
					meta.Ext = "yaml"
				}
				if meta.Ext != "yaml" && meta.Ext != "js" {
					return lib, errors.New("不支持的覆写类型")
				}
				name := "files/overrides/configs/" + id + "." + meta.Ext
				if meta.Ext == "yaml" && files[name] == nil && files[strings.TrimSuffix(name, "yaml")+"yml"] != nil {
					name = strings.TrimSuffix(name, "yaml") + "yml"
				}
				data, err = read(name)
				if err != nil {
					return lib, err
				}
				o = profile.Override{ID: id, Name: meta.Name, Ext: meta.Ext, Text: string(data)}
			}
			o.Disabled = slices.Contains(chain.Disabled, id)
			p.Overrides = append(p.Overrides, o)
		}
		entries[p.ID] = p
		order = append(order, p.ID)
	}
	for _, id := range order {
		if p, ok := entries[id]; ok {
			lib.Profiles = append(lib.Profiles, p)
			delete(entries, id)
		}
	}
	if len(lib.Profiles) == 0 && lib.Appearance == nil && lib.Desktop == nil && lib.SubData == nil {
		return lib, errors.New("备份中没有可恢复的配置")
	}
	lib.Active = body.Service.Active
	if lib.Active == "" && len(lib.Profiles) > 0 {
		lib.Active = lib.Profiles[0].ID
	}
	return lib, lib.Validate()
}
func Merge(local, incoming profile.Library) profile.Library {
	if len(local.Profiles) == 0 {
		return incoming
	}
	out := profile.Library{Active: local.Active, Profiles: slices.Clone(local.Profiles)}
	for _, p := range incoming.Profiles {
		if _, ok := local.Find(p.ID); !ok {
			out.Profiles = append(out.Profiles, p)
		}
	}
	return out
}
