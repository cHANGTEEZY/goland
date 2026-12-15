package main

import (
	"fmt"
	"testing"
	"testing/synctest"
)

func Test(t *testing.T) {
	type testCase struct {
		numDBs int
	}

	runCases := []testCase{
		{1},
		{3},
		{4},
	}

	submitCases := append(runCases, []testCase{
		{0},
		{13},
	}...)

	testCases := runCases
	if withSubmit {
		testCases = submitCases
	}
	skipped := len(submitCases) - len(testCases)

	getDBsChannel := func(numDBs int) (chan struct{}, <-chan struct{}) {
		signals := make(chan struct{})
		done := make(chan struct{})
		go func() {
			for i := 0; i < numDBs; i++ {
				signals <- struct{}{}
				fmt.Printf("Database %v is online\n", i+1)
			}
			close(done)
		}()
		return signals, done
	}

	for _, test := range testCases {
		fmt.Println("---------------------------------")
		fmt.Printf("Testing %v Databases...\n\n", test.numDBs)
		dbChan, done := getDBsChannel(test.numDBs)
		waitForDBs(test.numDBs, dbChan)
		<-done
		fmt.Println("PASS")
	}

	synctest.Test(t, checkWaitForDBsBlocks)
	if t.Failed() {
		return
	}

	fmt.Println("---------------------------------")
	if skipped > 0 {
		fmt.Printf("%d passed, 0 failed, %d skipped\n", len(testCases), skipped)
	} else {
		fmt.Printf("%d passed, 0 failed\n", len(testCases))
	}
}

func checkWaitForDBsBlocks(t *testing.T) {
	const numDBs = 3
	signals := make(chan struct{})
	defer close(signals)
	returned := make(chan struct{})
	go func() {
		waitForDBs(numDBs, signals)
		close(returned)
	}()

	for sent := 0; sent < numDBs; sent++ {
		synctest.Wait()
		select {
		case <-returned:
			t.Fatalf("waitForDBs returned after %d of %d database signals", sent, numDBs)
		default:
		}
		signals <- struct{}{}
	}

	<-returned
}

// withSubmit is set at compile time depending
// on which button is used to run the tests
var withSubmit = true
