// This file is part of YumeBox.
//
// YumeBox is free software: you can redistribute it and/or modify
// it under the terms of the GNU Affero General Public License as
// published by the Free Software Foundation, either version 3 of the
// License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Affero General Public License for more details.
//
// You should have received a copy of the GNU Affero General Public License
// along with this program. If not, see <https://www.gnu.org/licenses/>.
//
// Copyright (c)  YumeYucca 2025 - Present

package resources

import (
	"embed"
)

// Files contains the app artwork and navigation icons.
//
//go:embed icon.png regions/*.webp regions/night/*.webp nav/*.svg nav/flags/*.svg nav/flags/other/*.svg icons/*.svg
var Files embed.FS

// OPPOSans and its license are distributed together, unmodified.
//
//go:embed "fonts/OPPO Sans 4.0.ttf"
var OPPOSans []byte

//go:embed "fonts/OPPO Sans 4.0 License Notice.txt"
var OPPOSansLicense string
