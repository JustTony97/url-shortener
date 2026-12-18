// Package pool предоставляет типобезопасную обертку над sync.Pool с автоматическим сбросом состояния объектов.
package pool

import "sync"

// Resetter определяет интерфейс для объектов, поддерживающих сброс состояния.
type Resetter interface {
	Reset()
}

// Pool представляет собой потокобезопасный пул переиспользуемых объектов.
type Pool[T Resetter] struct {
	pool sync.Pool
}

// New создает и возвращает новый экземпляр Pool.
func New[T Resetter](newFuncs ...func() T) *Pool[T] {
	p := &Pool[T]{}
	if len(newFuncs) > 0 && newFuncs[0] != nil {
		fn := newFuncs[0]
		p.pool.New = func() any {
			return fn()
		}
	}
	return p
}

// Get извлекает объект из пула или создает новый.
func (p *Pool[T]) Get() T {
	v := p.pool.Get()
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

// Put сбрасывает состояние объекта и возвращает его в пул.
func (p *Pool[T]) Put(x T) {
	x.Reset()
	p.pool.Put(x)
}
