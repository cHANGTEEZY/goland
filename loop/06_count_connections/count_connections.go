package main

func countConnections(groupSize int) int {
	totalNumberOfConnections := 0

	for i := 0; i < groupSize; i++ {
		totalNumberOfConnections += i
	}

	return totalNumberOfConnections
}
