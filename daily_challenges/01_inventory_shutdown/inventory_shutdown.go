package main

type InventoryChange struct {
	Amount   int
	Shutdown bool
}

func totalBeforeShutdown(changes []InventoryChange) int {
	totalAmountBeforeShutdown := 0

	for _, value := range changes {
		if value.Amount == 0 {
			continue
		}

		if value.Shutdown {
			break
		}

		totalAmountBeforeShutdown += value.Amount
	}

	return totalAmountBeforeShutdown

}
