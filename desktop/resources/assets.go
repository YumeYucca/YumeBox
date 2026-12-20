// SPDX-License-Identifier: AGPL-3.0-only

package resources

import (
	"embed"
)

// Files contains the icons and bundled override templates.
//
//go:embed icon.png nav/*.svg icons/*.svg builtin/*.yaml builtin/*.js
var Files embed.FS
