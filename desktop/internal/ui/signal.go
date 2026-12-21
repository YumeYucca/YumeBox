package ui

import "reflect"

type Signal[T any] struct {
	v   T
	ptr *T
}

func NewSignal[T any](v T) *Signal[T]                        { return &Signal[T]{v: v} }
func NewSignalFunc[T any](v T, _ func(T, T) bool) *Signal[T] { return &Signal[T]{v: v} }
func (s *Signal[T]) Get() T {
	if s.ptr != nil {
		return *s.ptr
	}
	return s.v
}
func (s *Signal[T]) Peek() T { return s.Get() }
func (s *Signal[T]) Ptr() *T {
	if s.ptr != nil {
		return s.ptr
	}
	return &s.v
}
func (s *Signal[T]) Set(v T) {
	p := s.Ptr()
	if reflect.DeepEqual(*p, v) {
		return
	}
	*p = v
	if appCtx != nil {
		appCtx.Invalidate()
	}
}
func (s *Signal[T]) Update(fn func(T) T) { s.Set(fn(s.Get())) }
