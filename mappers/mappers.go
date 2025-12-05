package mappers

type Mapper[T any, V any] func(T) V

var (
	STR_LEN Mapper[any, int] = func(str any) int {
		return len(str.(string))
	}
	IDENTITY Mapper[any, any] = func(v any) any {
		return v
	}
)
