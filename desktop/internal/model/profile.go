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

package model

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"
)

const MaxSize = 32 << 20

type Profile struct {
	Files                                                           map[string][]byte `json:",omitempty"`
	ID                                                              string
	Name, Source, AndroidType                                       string
	Interval, Upload, Download, Total, Expire, CreatedAt, UpdatedAt int64
	Content                                                         []byte
}

func (p Profile) Encrypted() bool {
	return bytes.HasPrefix(p.Content, []byte("age-encryption.org/v1")) || bytes.HasPrefix(p.Content, []byte("-----BEGIN AGE ENCRYPTED FILE-----"))
}
func (p Profile) Remote() bool {
	u, err := url.Parse(p.Source)
	return err == nil && u.Host != "" && (u.Scheme == "http" || u.Scheme == "https")
}
func (p Profile) Due(now time.Time) bool {
	return p.Remote() && p.Interval > 0 && now.UnixMilli()-p.UpdatedAt >= p.Interval
}
func (p Profile) Clone() Profile {
	out := p
	out.ID = newID()
	out.Name += " · 副本"
	out.CreatedAt = time.Now().UnixMilli()
	out.Content = bytes.Clone(p.Content)
	if len(p.Files) > 0 {
		out.Files = make(map[string][]byte, len(p.Files))
		for k, v := range p.Files {
			out.Files[k] = bytes.Clone(v)
		}
	}
	return out
}

type Library struct {
	Active   string
	Profiles []Profile
}

func (l Library) Find(id string) (Profile, bool) {
	for _, p := range l.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}
func (l Library) Current() (Profile, bool) { return l.Find(l.Active) }
func (l Library) With(p Profile) Library {
	l.Profiles = append([]Profile(nil), l.Profiles...)
	if l.Active == "" {
		l.Active = p.ID
	}
	for i, entry := range l.Profiles {
		if p.ID == entry.ID {
			l.Profiles[i] = p
			return l
		}
	}
	l.Profiles = append(l.Profiles, p)
	return l
}
func (l Library) Remove(id string) Library {
	out := Library{Active: l.Active}
	for _, p := range l.Profiles {
		if p.ID != id {
			out.Profiles = append(out.Profiles, p)
		}
	}
	if id == l.Active {
		out.Active = ""
		if len(out.Profiles) > 0 {
			out.Active = out.Profiles[0].ID
		}
	}
	return out
}
func (l Library) Move(i, j int) Library {
	if i < 0 || i >= len(l.Profiles) || j < 0 || j >= len(l.Profiles) {
		return l
	}
	l.Profiles = append([]Profile(nil), l.Profiles...)
	l.Profiles[i], l.Profiles[j] = l.Profiles[j], l.Profiles[i]
	return l
}
func (l Library) Validate() error {
	seen := map[string]bool{}
	for _, p := range l.Profiles {
		if !validUUID(p.ID) || seen[p.ID] || len(p.Content) == 0 || len(p.Content) > MaxSize || strings.TrimSpace(p.Name) == "" {
			return errors.New("配置名称、内容或标识无效")
		}
		if err := p.CheckFiles(); err != nil {
			return err
		}
		seen[p.ID] = true
	}
	if len(seen) > 0 && !seen[l.Active] {
		return errors.New("当前配置不存在")
	}
	return nil
}

// ProviderPath validates a provider attachment path. Provider files are
// supplied explicitly by the user; never open a path from a subscription.
func ProviderPath(name string) (string, error) {
	name = strings.TrimPrefix(strings.TrimSpace(name), "./")
	if !fs.ValidPath(name) || name == "." || strings.ContainsAny(name, "\\:\x00") || name == "config.yaml" || name == "cache.db" || name == ".cache" || strings.HasSuffix(name, ".mmdb") || strings.HasSuffix(name, ".metadb") || name == "geosite.dat" {
		return "", errors.New("请输入配置中的相对文件路径")
	}
	return name, nil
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

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
				return false
			}
		}
	}
	return true
}

func newID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		panic(err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
