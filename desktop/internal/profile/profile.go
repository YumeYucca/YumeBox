// SPDX-License-Identifier: AGPL-3.0-only
package profile

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/storage"
	"github.com/google/uuid"
)

const MaxSize = 32 << 20

type Override struct {
	ID, Name, Ext, Text string
	Disabled            bool
}
type Profile struct {
	Files                                                           map[string][]byte `json:",omitempty"`
	ID                                                              string
	Name, Source, UserAgent, AndroidType                            string
	Interval, Upload, Download, Total, Expire, CreatedAt, UpdatedAt int64
	Content                                                         []byte
	Overrides                                                       []Override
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
func New(name string) Profile {
	return Profile{ID: uuid.NewString(), Name: strings.TrimSpace(name), CreatedAt: time.Now().UnixMilli()}
}
func (p Profile) Clone() Profile {
	out := p
	out.ID = uuid.NewString()
	out.Name += " · 副本"
	out.CreatedAt = time.Now().UnixMilli()
	out.Overrides = append([]Override(nil), p.Overrides...)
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

// The SQLite transaction is the commit point. Files used by a core are staged
// per generation from this immutable copy, never over a running subscription.
func (l Library) Save(s *storage.Store) error {
	if err := l.Validate(); err != nil {
		return err
	}
	return s.Save("profiles", l)
}
func (l Library) Validate() error {
	seen := map[string]bool{}
	for _, p := range l.Profiles {
		if uuid.Validate(p.ID) != nil || seen[p.ID] || len(p.Content) == 0 || len(p.Content) > MaxSize || strings.TrimSpace(p.Name) == "" {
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
func Read(r io.Reader) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSize || len(bytes.TrimSpace(data)) == 0 {
		return nil, errors.New("配置为空或超过 32 MiB")
	}
	return data, nil
}
func FromFile(path string) (Profile, error) {
	name := filepath.Base(path)
	p := New(strings.TrimSuffix(name, filepath.Ext(name)))
	f, err := os.Open(path)
	if err != nil {
		return p, err
	}
	defer f.Close()
	p.Content, err = Read(f)
	p.UpdatedAt = time.Now().UnixMilli()
	return p, err
}
func Fetch(ctx context.Context, p Profile) (Profile, error) {
	if !p.Remote() {
		return p, errors.New("请输入 HTTP(S) 订阅地址")
	}
	firstDownload := len(p.Content) == 0
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.Source, nil)
	if err != nil {
		return p, errors.New("订阅地址无效")
	}
	agent := p.UserAgent
	if agent == "" {
		agent = "YumeBox/1.0.0 (Desktop; Mihomo)"
	}
	req.Header.Set("User-Agent", agent)
	response, err := (&http.Client{Timeout: 45 * time.Second}).Do(req)
	if err != nil {
		return p, errors.New("订阅下载失败，请检查地址和网络")
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return p, fmt.Errorf("订阅返回 HTTP %d", response.StatusCode)
	}
	body, err := Read(response.Body)
	if err != nil {
		return p, err
	}
	if p.Encrypted() && !bytes.HasPrefix(body, []byte("age-encryption.org/v1")) && !bytes.HasPrefix(body, []byte("-----BEGIN AGE ENCRYPTED FILE-----")) {
		return p, errors.New("加密订阅返回了明文内容，保留原配置")
	}
	p.Content = body
	p.UpdatedAt = time.Now().UnixMilli()
	if p.Name == "" {
		p.Name = response.Header.Get("Profile-Title")
		if p.Name == "" {
			p.Name = response.Header.Get("Subscription-Title")
		}
		if s, ok := strings.CutPrefix(p.Name, "base64:"); ok {
			if b, e := base64.StdEncoding.DecodeString(s); e == nil {
				p.Name = string(b)
			}
		} else if title, e := url.PathUnescape(strings.TrimPrefix(p.Name, "UTF-8''")); e == nil {
			p.Name = title
		}
		if p.Name == "" {
			_, params, _ := mime.ParseMediaType(response.Header.Get("Content-Disposition"))
			p.Name = params["filename"]
		}
		if p.Name == "" {
			p.Name = req.URL.Hostname()
		}
	}
	for _, key := range []string{"Profile-Update-Interval", "Subscription-Update-Interval"} {
		if n, e := strconv.ParseInt(response.Header.Get(key), 10, 32); e == nil && n > 0 {
			if p.Interval == 0 && firstDownload && n <= 8760 {
				p.Interval = n * 3600000
			}
			break
		}
	}
	for _, field := range strings.Split(response.Header.Get("Subscription-Userinfo"), ";") {
		k, v, ok := strings.Cut(strings.TrimSpace(field), "=")
		if !ok {
			continue
		}
		n, e := strconv.ParseInt(strings.TrimSpace(v), 10, 64)
		if e != nil || n < 0 {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(k)) {
		case "upload":
			p.Upload = n
		case "download":
			p.Download = n
		case "total":
			p.Total = n
		case "expire":
			p.Expire = n * 1000
		}
	}
	return p, nil
}
