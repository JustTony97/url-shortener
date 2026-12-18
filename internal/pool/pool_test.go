package pool_test

import (
	"reflect"
	"testing"

	"github.com/JustTony97/url-shortener.git/internal/pool"
)

type MockItem struct {
	Value int
	Items []string
}

func (m *MockItem) Reset() {
	m.Value = 0
	m.Items = m.Items[:0]
}

func TestNew(t *testing.T) {
	tests := []struct {
		name    string
		newFunc func() *MockItem
		wantNil bool
	}{
		{
			name:    "без аргументов",
			newFunc: nil,
			wantNil: false,
		},
		{
			name:    "с функцией инициализации",
			newFunc: func() *MockItem { return &MockItem{Value: 42} },
			wantNil: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got *pool.Pool[*MockItem]
			if tt.newFunc == nil && tt.name == "без аргументов" {
				got = pool.New[*MockItem]()
			} else {
				got = pool.New(tt.newFunc)
			}

			if (got == nil) != tt.wantNil {
				t.Errorf("pool.New() = %v, wantNil = %v", got, tt.wantNil)
			}
		})
	}
}

func TestPool_Get(t *testing.T) {
	tests := []struct {
		name string
		pool *pool.Pool[*MockItem]
		want *MockItem
	}{
		{
			name: "без функции инициализации возвращает zero value",
			pool: pool.New[*MockItem](),
			want: nil,
		},
		{
			name: "с nil вместо функции возвращает zero value",
			pool: pool.New[*MockItem](nil),
			want: nil,
		},
		{
			name: "с функцией инициализации возвращает новый объект",
			pool: pool.New(func() *MockItem { return &MockItem{Value: 10} }),
			want: &MockItem{Value: 10},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.pool.Get()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Get() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestPool_Put(t *testing.T) {
	tests := []struct {
		name  string
		input *MockItem
		want  *MockItem
	}{
		{
			name: "сбрасывает поля структуры перед возвратом в пул",
			input: &MockItem{
				Value: 99,
				Items: []string{"a", "b"},
			},
			want: &MockItem{
				Value: 0,
				Items: []string{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := pool.New[*MockItem]()
			p.Put(tt.input)

			if !reflect.DeepEqual(tt.input, tt.want) {
				t.Errorf("после Put() объект = %+v, want %+v", tt.input, tt.want)
			}

			got := p.Get()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Get() после Put() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
