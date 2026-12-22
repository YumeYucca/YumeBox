// SPDX-License-Identifier: AGPL-3.0-only

package resources

import (
	"embed"
)

// Files contains the app artwork and navigation icons.
//
//go:embed icon.png regions/*.webp regions/dark/*.webp nav/*.svg nav/flags/*.svg nav/flags/other/*.svg icons/*.svg
var Files embed.FS
