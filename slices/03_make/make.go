package main

func getMessageCosts(messages []string) []float64 {
	messageCostsSlice := make([]float64, len(messages))

	for index, message := range messages {
		messageCost := len(message)
		messageCostsSlice[index] = float64(messageCost) * 0.01
	}

	return messageCostsSlice
}
