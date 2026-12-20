// SPDX-License-Identifier: AGPL-3.0-only
package backup

import (
	"errors"
	"regexp"
	"slices"

	"github.com/YumeYucca/YumeBox/internal/model"
)

const desktopFile = "desktop/settings-v1.json"

var accentPattern = regexp.MustCompile("^#[A-Fa-f0-9]{6}$")

func validateDesktop(d Desktop) error {
	c := d.Settings
	if d.Version != 1 || c.Port < 1 || c.Port > 65535 || !accentPattern.MatchString(c.Accent) || !slices.Contains(model.Blends, c.Blend) || c.Clarity < 0 || c.Clarity > 1 || c.Blur < 0 || c.Blur > 100 || c.Contrast < 0 || c.Contrast > 3 || c.Saturation < 0 || c.Saturation > 3 || c.Brightness < -1 || c.Brightness > 1 || c.Noise < 0 || c.Noise > .1 {
		return errors.New("桌面设置版本或参数无效")
	}
	return nil
}
