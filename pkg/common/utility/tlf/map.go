package tlf

func Map[From, To any](arr []From, fn func(From) To) []To {
	res := make([]To, 0, len(arr))
	for _, v := range arr {
		res = append(res, fn(v))
	}
	return res
}
