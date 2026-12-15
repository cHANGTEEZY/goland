// go routine is a lightweight thread managed by go runtime

// Key points
// 	Cheap: A goroutine starts with only a few kilobytes of stack, so you can run thousands of them.
// 	Not waiting by default: When main returns, the program exits and all goroutines stop. That's why the time.Sleep is there. In real code, use sync.WaitGroup or channels to wait properly instead of sleeping.
// 	Concurrent, not necessarily parallel: Goroutines are multiplexed onto OS threads by the runtime. They can run in parallel on multiple cores, depending on GOMAXPROCS.

package main

import (
	"fmt"
	"time"
)

func sendEmail(message string) {
	go func() {
		time.Sleep(time.Millisecond * 250)
		fmt.Printf("Email received: '%s'\n", message)
	}()
	fmt.Printf("Email sent: '%s'\n", message)
}

// Don't touch below this line

func test(message string) {
	sendEmail(message)
	time.Sleep(time.Millisecond * 500)
	fmt.Println("========================")
}

func main() {
	test("Hello there Kaladin!")
	test("Hi there Shallan!")
	test("Hey there Dalinar!")
}
