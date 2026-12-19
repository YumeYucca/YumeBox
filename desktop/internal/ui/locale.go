// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	"github.com/YumeYucca/YumeBox-Desktop/internal/locale"
)

func (a *workspace) language() string             { return locale.Resolve(a.cfg.Peek().Language) }
func (a *workspace) tr(key string) string         { return locale.Text(a.language(), key) }
func (a *workspace) dateLabel(t time.Time) string { return locale.Date(a.language(), t) }
