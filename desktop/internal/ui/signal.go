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

import "github.com/egoist/mygo/ui"

// Signal is mygo 1.0's reactive signal, re-exported under the app's name.
type Signal[T any] = ui.Signal[T]

func NewSignal[T comparable](v T) *Signal[T] { return ui.NewSignal(v) }

func NewSignalFunc[T any](v T, equal func(T, T) bool) *Signal[T] {
	return ui.NewSignalFunc(v, equal)
}
