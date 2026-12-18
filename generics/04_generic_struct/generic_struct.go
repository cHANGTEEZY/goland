package main

type envelope[T any] struct {
	recipient string
	payload   T
}

func createEnvelopes[T any](recipients []string, payload T) []envelope[T] {
	result := make([]envelope[T], 0, len(recipients))

	for _, r := range recipients {
		result = append(result, envelope[T]{recipient: r, payload: payload})
	}

	return result
}
