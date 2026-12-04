package main

import (
	"fmt"
	"testing"
)

func formatChanges(changes []InventoryChange) string {
	result := ""
	for _, change := range changes {
		result += fmt.Sprintf("  * Amount: %d, Shutdown: %t\n", change.Amount, change.Shutdown)
	}
	return result
}

func Test(t *testing.T) {
	type testCase struct {
		changes  []InventoryChange
		expected int
	}

	runCases := []testCase{
		{[]InventoryChange{{12, false}, {0, false}, {-3, false}, {8, true}, {50, false}}, 9},
		{[]InventoryChange{{5, false}, {0, false}, {4, false}, {2, true}}, 9},
	}

	submitCases := append(runCases, []testCase{
		{[]InventoryChange{{99, true}, {10, false}}, 0},
		{[]InventoryChange{{7, false}, {0, false}, {-2, false}}, 5},
		{[]InventoryChange{{10, false}, {0, false}, {-4, false}, {6, false}, {1, true}, {30, false}}, 12},
	}...)

	testCases := runCases
	if withSubmit {
		testCases = submitCases
	}

	skipped := len(submitCases) - len(testCases)
	passCount := 0
	failCount := 0

	for _, test := range testCases {
		result := totalBeforeShutdown(test.changes)
		if result != test.expected {
			failCount++
			t.Errorf(`---------------------------------
Input:
%sExpected: %d
Actual:   %d
Fail
`, formatChanges(test.changes), test.expected, result)
		} else {
			passCount++
			fmt.Printf(`---------------------------------
Input:
%sExpected: %d
Actual:   %d
Pass
`, formatChanges(test.changes), test.expected, result)
		}
	}

	fmt.Println("---------------------------------")
	if skipped > 0 {
		fmt.Printf("%d passed, %d failed, %d skipped\n", passCount, failCount, skipped)
	} else {
		fmt.Printf("%d passed, %d failed\n", passCount, failCount)
	}
}

// withSubmit is set at compile time depending
// on which button is used to run the tests
var withSubmit = true
