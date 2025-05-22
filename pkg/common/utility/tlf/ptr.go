package tlf

func Ptr[T any](v T) *T {
	return &v
}
