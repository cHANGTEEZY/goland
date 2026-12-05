package main

type cost struct {
	day   int
	value float64
}

func getDayCosts(costs []cost, day int) []float64 {
	dayCostsSlice := make([]float64, 0)

	for _, current := range costs {
		if current.day == day {
			dayCostsSlice = append(dayCostsSlice, float64(current.value))
		}
	}

	return dayCostsSlice
}
