// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	engine "github.com/YumeYucca/YumeBox/internal/features/core"
	"github.com/YumeYucca/YumeBox/internal/profile"

	"github.com/egoist/mygo/ui/editor"
)

type draft struct {
	original                           profile.Profile
	p                                  profile.Profile
	name, source, agent, interval, key *Signal[string]
	tab, section                       *Signal[int]
	advanced                           *Signal[bool]
	docs                               []*editor.State
	preview                            *Signal[*engine.Inspection]

	confirmDiscard            bool
	previewMode               string
	routeOpen                 bool
	routeKind, routeCondition string
	routeTarget               string
}

func document(text, filename string) *editor.State {
	buf := editor.NewBuffer(text)
	buf.SetLanguage(editor.LanguageFor(filename))
	return &editor.State{Buffer: buf}
}

func (a *workspace) edit(p profile.Profile) {
	if existing := a.form.Peek(); existing != nil && existing.dirty() {
		a.navigate("配置")
		a.problem.Set("请先保存或放弃当前编辑")
		return
	}
	a.openDraft(p)
}

func (a *workspace) openDraft(p profile.Profile) {
	original := p
	p.Overrides = append([]profile.Override{}, p.Overrides...)
	d := &draft{original: original, p: p, name: NewSignal(p.Name), source: NewSignal(p.Source), agent: NewSignal(p.UserAgent), interval: NewSignal(strconv.FormatInt(p.Interval/3600000, 10)), key: NewSignal(a.keys[p.ID]), tab: NewSignal(0), section: NewSignal(0), advanced: NewSignal(false), preview: NewSignal[*engine.Inspection](nil), previewMode: "最终配置", routeKind: profile.RouteTypes[0], routeTarget: "DIRECT"}
	if len(p.Content) > 0 && !p.Encrypted() && p.Name != "" {
		d.section.Set(1)
	}
	text := string(p.Content)
	if p.Encrypted() {
		text = ""
	}
	d.docs = append(d.docs, document(text, "config.yaml"))
	for _, o := range p.Overrides {
		d.docs = append(d.docs, document(o.Text, "override."+o.Ext))
	}
	a.form.Set(d)
	a.navigate("配置")
}

func (d *draft) collect() (profile.Profile, error) {
	p := d.p
	p.Name = strings.TrimSpace(d.name.Peek())
	p.Source = strings.TrimSpace(d.source.Peek())
	p.UserAgent = d.agent.Peek()
	hours, err := strconv.Atoi(d.interval.Peek())
	if err != nil || hours < 0 || hours > 8760 {
		return p, fmt.Errorf("更新间隔请输入 0–8760 小时")
	}
	p.Interval = int64(hours) * 3600000
	if p.Source != "" && !p.Remote() && !(p.AndroidType == "File" && p.Source == d.p.Source) {
		return p, fmt.Errorf("订阅链接无效")
	}
	if !p.Encrypted() {
		p.Content = []byte(d.docs[0].Buffer.String())
	}
	p.Overrides = append([]profile.Override(nil), p.Overrides...)
	for i := range p.Overrides {
		p.Overrides[i].Text = d.docs[i+1].Buffer.String()
	}
	if p.Name == "" && !p.Remote() {
		return p, fmt.Errorf("请填写配置名称")
	}
	return p, nil
}

func (a *workspace) submit(d *draft, preview bool) {
	p, err := d.collect()
	if err != nil {
		a.problem.Set(err.Error())
		return
	}
	key := d.key.Peek()
	cfg := a.cfg.Peek()
	lib := a.library.Peek()
	previousSource := d.p.Source
	a.run("处理配置", func(ctx context.Context) (completion, error) {
		if p.Remote() && (len(p.Content) == 0 || p.Source != previousSource) {
			var e error
			p, e = profile.Fetch(ctx, p, cfg.UserAgent)
			if e != nil {
				return nil, e
			}
		}
		if p.Encrypted() && key == "" {
			return func() { a.openDraft(p); a.problem.Set("请填写 AGE 密钥") }, nil
		}
		if len(p.Content) == 0 {
			return nil, fmt.Errorf("请输入订阅链接或 YAML 内容")
		}
		if p.Name == "" {
			return nil, fmt.Errorf("请填写配置名称")
		}
		if preview {
			result, err := a.core.Inspect(ctx, p, key, cfg)
			if err != nil {
				return nil, err
			}
			return func() { d.preview.Set(&result) }, nil
		}
		if p.UpdatedAt == 0 {
			p.UpdatedAt = time.Now().UnixMilli()
		}
		return func() { a.changeLibrary(lib.With(p), &p, key) }, nil
	})
}
