// SPDX-License-Identifier: AGPL-3.0-only

package ui

import "github.com/egoist/mygo/ui"

// Signal is mygo 1.0's reactive signal, re-exported under the app's name.
type Signal[T any] = ui.Signal[T]

func NewSignal[T comparable](v T) *Signal[T] { return ui.NewSignal(v) }

func NewSignalFunc[T any](v T, equal func(T, T) bool) *Signal[T] {
	return ui.NewSignalFunc(v, equal)
}
