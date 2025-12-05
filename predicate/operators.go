package predicate

import (
	"github.com/victorbetoni/goval/mappers"
	"github.com/victorbetoni/goval/operator"
	"golang.org/x/exp/constraints"
)

func And[T any](predicates ...Predicate[T]) Predicate[T] {
	return func(v T) bool {
		for _, predicate := range predicates {
			if !predicate(v) {
				return false
			}
		}
		return true
	}
}

func Or[T any](predicates ...Predicate[T]) Predicate[T] {
	return func(v T) bool {
		for _, predicate := range predicates {
			if predicate(v) {
				return true
			}
		}
		return false
	}
}

func NewMapped[T constraints.Ordered](
	m mappers.Mapper[any, T],
	op operator.Operator,
	t T,
) Predicate[any] {

	return func(v any) bool {
		val := m(v)

		switch op {
		case operator.Less:
			return val < t
		case operator.Greater:
			return val > t
		case operator.Eq:
			return val == t
		case operator.NotEq:
			return val != t
		case operator.LessEq:
			return val <= t
		case operator.GreaterEq:
			return val >= t
		default:
			return false
		}
	}
}

func New[T constraints.Ordered](
	op operator.Operator,
	t T,
) Predicate[any] {
	identity := mappers.Mapper[any, T](func(v any) T {
		return v.(T)
	})
	return NewMapped(identity, op, t)

}
