// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"fmt"
	"sync"

	"github.com/YumeYucca/YumeBox/internal/model"

	"github.com/lobehub/lobe-mygo/pkg/theme"
)

// themeConfigs caches Lobe UI configs by interface font and scale. Every
// Lobe component reads its colors and metrics from the active Config, so the
// app and the component library always share one token set.
var (
	themeConfigsMu sync.Mutex
	themeConfigs   = map[string]*theme.Config{}
)

func currentLobeConfig() *theme.Config {
	family, _ := fontChoice.Load().(string)
	scale := fontScale()
	key := fmt.Sprintf("%s|%.3f", family, scale)

	themeConfigsMu.Lock()
	defer themeConfigsMu.Unlock()
	if cfg, ok := themeConfigs[key]; ok {
		return cfg
	}

	light := scaledTokens(*theme.Light(), scale)
	dark := scaledTokens(*theme.Dark(), scale)
	cfg := theme.NewConfig(light, dark)
	for _, isDark := range []bool{false, true} {
		uiTheme := cfg.Theme(isDark)
		if family != "" {
			uiTheme.Font = family
		}
		uiTheme.FontSize = model.DefaultFontSize * scale
	}
	themeConfigs[key] = cfg
	return cfg
}

func scaledTokens(t theme.Tokens, scale float32) theme.Tokens {
	if scale == 1 {
		return t
	}
	for _, size := range []*float32{
		&t.FontSize, &t.FontSizeSM, &t.FontSizeLG, &t.FontSizeXL,
		&t.FontSizeHeading1, &t.FontSizeHeading2, &t.FontSizeHeading3,
		&t.FontSizeHeading4, &t.FontSizeHeading5,
	} {
		*size *= scale
	}
	return t
}

// paletteFor maps the active Lobe UI tokens onto the app's legacy color
// names. Components themselves read theme.TokensOf directly.
func paletteFor() *palette {
	tk := theme.TokensOf(appCtx)
	return paletteFromTokens(tk)
}

func paletteFromTokens(tk *theme.Tokens) *palette {
	return &palette{
		dark:                tk.Dark,
		base:                tk.BgLayout,
		sidebar:             tk.BgLayout,
		text:                tk.Text,
		textMuted:           tk.TextSecondary,
		textFaint:           tk.TextTertiary,
		rowHover:            tk.FillTertiary,
		rowSelected:         tk.FillSecondary,
		rowSelectedInactive: tk.FillSecondary,
		card:                tk.BgContainer,
		cardBorder:          tk.Border,
		control:             tk.BgContainer,
		controlHover:        tk.FillTertiary,
		divider:             tk.BorderSecondary,
		chip:                tk.FillTertiary,
		attention:           tk.Warning,
		danger:              tk.Error,
		success:             tk.Success,
		accent:              tk.Primary,
		accentFill:          tk.Primary,
		accentHover:         tk.PrimaryHover,
		onAccent:            tk.PrimaryForeground,
		overlay:             tk.BgMask,
		popover:             tk.BgElevated,
	}
}
