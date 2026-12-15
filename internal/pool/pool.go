package pool

import "sync"

type Resetter interface {
	Reset()
}

type Pool[T Resetter] struct {
	pool sync.Pool
}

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

func (p *Pool[T]) Get() T {
	v := p.pool.Get()
	if v == nil {
		var zero T
		return zero
	}
	return v.(T)
}

func (p *Pool[T]) Put(x T) {
	x.Reset()
	p.pool.Put(x)
}
