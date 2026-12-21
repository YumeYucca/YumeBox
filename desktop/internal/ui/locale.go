// SPDX-License-Identifier: AGPL-3.0-only

package ui

import (
	"time"

	"github.com/YumeYucca/YumeBox/internal/locale"
)

func (a *workspace) language() string              { return locale.Resolve(a.cfg.Peek().Language) }
func (a *workspace) tr(key string) string          { return locale.Text(a.language(), key) }
func (a *workspace) dayLabel(t time.Time) string   { return locale.Day(a.language(), t) }
func (a *workspace) monthName(m time.Month) string { return locale.Month(a.language(), m) }
