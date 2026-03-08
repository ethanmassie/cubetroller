package utils

// True if at least one value passes the predicate
func Some[T any](xs []T, predicate func(x T) bool) bool {
	for _, x := range xs {
		if predicate(x) {
			return true
		}
	}

	return false
}

// True if every value passes the predicate
func Every[T any](xs []T, predicate func(x T) bool) bool {
	// everything passes if nothing fails or (not some not predicate)
	return !Some(xs, func(x T) bool {
		return !predicate(x)
	})
}

func Map[T any, R any](xs []T, projection func(x T) R) []R {
	result := make([]R, len(xs))
	for _, x := range xs {
		result = append(result, projection(x))
	}

	return result
}

func Find[T any](xs []T, predicate func(x T) bool) *T {
	for _, x := range xs {
		if predicate(x) {
			return &x
		}
	}

	return nil
}
