package main

func Filter[T any](arr []T, predicate func(T) bool) []T {
	var resultSlice []T

	for _, item := range arr {
		if predicate(item) {
			resultSlice = append(resultSlice, item)
		}
	}

	return resultSlice
}
