package main

type email struct {
	recipient string
	subject   string
}

type receipt struct {
	amount int
}

type inbox struct {
	events []any
}

func (in inbox) Select[T any]() []T {
	result := []T{}
	for _, event := range in.events {
		if value, ok := event.(T); ok {
			result = append(result, value)
		}
	}
	return result
}
