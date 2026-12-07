package utils

func Yolo[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func AbsInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
