package main

import "fmt"

type divideError struct {
	dividend float64
}

// ?
func (d divideError) Error() string {
	return fmt.Sprintf("cannot divide %.f by zero", d.dividend)
}

func divide(dividend, divisor float64) (float64, error) {
	if divisor == 0 {
		return 0, divideError{dividend: dividend}
	}
	return dividend / divisor, nil
}
