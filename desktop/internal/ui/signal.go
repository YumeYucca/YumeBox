// SPDX-License-Identifier: AGPL-3.0-only

package ui

import "sync"

// Signal is the app's observable value. Views read it while MyGo builds a
// frame; Set schedules another frame of every open window. Values live on
// the main thread through Window.Update, while the lock lets background
// readers Peek safely.
type Signal[T any] struct {
	mu sync.RWMutex
	v  T
}

func NewSignal[T any](v T) *Signal[T] { return &Signal[T]{v: v} }

func NewSignalFunc[T any](v T, _ func(T, T) bool) *Signal[T] { return NewSignal(v) }

func (s *Signal[T]) Get() T {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.v
}

func (s *Signal[T]) Peek() T { return s.Get() }

func (s *Signal[T]) Set(v T) {
	s.mu.Lock()
	s.v = v
	s.mu.Unlock()
	requestRefresh()
}

func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.Get())) }

// Ptr returns a pointer for input widgets. Only call it while building the
// view, on the main thread, and do not hold it past the frame.
func (s *Signal[T]) Ptr() *T {
	return &s.v
}

// OwnedWrite reports whether the writer may set the signal; every Signal
// is owned by its workspace now.
func (s *Signal[T]) OwnedWrite() *Signal[T] { return s }

var requestRefresh = func() {}
