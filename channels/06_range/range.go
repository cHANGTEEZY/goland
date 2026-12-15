package main

func concurrentFib(n int) []int {
	concurrentCh := make(chan int, n)
	fibonacciNumbers := make([]int, n)

	go fibonacci(n, concurrentCh)

	for i := range fibonacciNumbers {
		fibonacciNumbers[i] = <-concurrentCh
	}

	return fibonacciNumbers
}

func fibonacci(n int, ch chan int) {
	x, y := 0, 1
	for i := 0; i < n; i++ {
		ch <- x
		x, y = y, x+y
	}
	close(ch)

}
