// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"github.com/YumeYucca/YumeBox/internal/model"
	"github.com/google/uuid"
)

const desktopFile = "desktop/settings-v1.json"

var accentPattern = regexp.MustCompile("^#[A-Fa-f0-9]{6}$")

func validateDesktop(d Desktop) error {
	c := d.Settings
	if d.Version != 1 || c.Port < 1 || c.Port > 65535 || !accentPattern.MatchString(c.Accent) {
		return errors.New("桌面设置版本或参数无效")
	}
	if c.SidebarWidth < 0 || c.SidebarWidth > model.MaxSidebarWidth || c.Network != model.System && c.Network != model.CoreOnly && c.Network != model.Tun || c.Order != "原始顺序" && c.Order != "按名称" && c.Order != "按延迟" || c.Layout != "卡片" && c.Layout != "列表" || c.Theme != "跟随系统" && c.Theme != "浅色" && c.Theme != "深色" || strings.ContainsAny(c.UserAgent, "\r\n") {
		return errors.New("桌面设置版本或参数无效")
	}
	seenProfiles := map[string]bool{}
	for _, extra := range d.Profiles {
		if uuid.Validate(extra.ID) != nil || seenProfiles[extra.ID] || extra.UpdatedAt < 0 || strings.ContainsAny(extra.UserAgent, "\r\n") {
			return errors.New("桌面备份配置元数据无效")
		}
		seenProfiles[extra.ID] = true
	}
	if d.Backends != nil {
		if len(*d.Backends) > 512 {
			return errors.New("备份中的外部控制器数量过多")
		}
		seen := map[string]bool{}
		for _, entry := range *d.Backends {
			if entry.ID == "" || strings.ContainsAny(entry.ID, "\r\n\t") || seen[entry.ID] || validateBackend(entry.Endpoint) != nil {
				return errors.New("备份中的外部控制器地址无效")
			}
			seen[entry.ID] = true
		}
	}
	return nil
}

func validateBackend(endpoint string) error {
	u, err := url.Parse(endpoint)
	if err != nil || endpoint != strings.TrimSpace(endpoint) || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return errors.New("备份中的外部控制器地址无效")
	}
	return nil
}
