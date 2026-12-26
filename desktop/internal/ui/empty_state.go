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

package ui

import (
	"github.com/YumeYucca/YumeBox/desktop/internal/dashboard"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type emptyAnim = dashboard.EmptyAnim

const (
	emptySceneInbox   = dashboard.EmptySceneInbox
	emptySceneSearch  = dashboard.EmptySceneSearch
	emptySceneDone    = dashboard.EmptySceneDone
	emptySceneOffline = dashboard.EmptySceneOffline
)

func (a *workspace) emptyStateFill(pal *palette, bg s.Color, key string, scene dashboard.EmptyScene, title, description string, action func() ui.Element) ui.Element {
	if a.emptyAnims == nil {
		a.emptyAnims = map[string]*emptyAnim{}
	}
	states := dashboard.EmptyStates{Anims: a.emptyAnims}
	return states.Fill(dashboard.Colors(pal.dark), bg, key, scene, title, description, action)
}
