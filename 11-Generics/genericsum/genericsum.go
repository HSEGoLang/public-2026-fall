//go:build !solution

package genericsum

// Подберите ограничения по операциям в теле каждой функции.
func Min[T any](a, b T) T {
	_, _ = a, b

	panic("not implemented")
}

func SortSlice[S ~[]T, T any](s S) {
	_ = s

	panic("not implemented")
}

func MapsEqual[M ~map[K]V, K comparable, V any](a, b M) bool {
	_, _ = a, b

	panic("not implemented")
}

func SliceContains[S ~[]T, T any](s S, v T) bool {
	_, _ = s, v

	panic("not implemented")
}
