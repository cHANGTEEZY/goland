package main

// should return last element from slice no matter slice type
// slice only holds 1 type

// we have slice of type t
func getLast[T any](s []T) T {
	var lastElement T

	if len(s) == 0 {
		return lastElement
	}

	lastElement = s[len(s) - 1]

	return lastElement
}
