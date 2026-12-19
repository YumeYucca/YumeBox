// SPDX-License-Identifier: AGPL-3.0-only

package resources

import (
	"embed"
)

// Files contains the artwork, navigation icons and bundled override templates.
//
//go:embed icon.png wallpaper.jpg sky.webp nav/*.svg builtin/*.yaml builtin/*.js
var Files embed.FS
