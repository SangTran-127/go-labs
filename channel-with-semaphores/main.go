package main

import (
	"fmt"
	"time"
)

func main() {
	ch := NewChannel[string](1)
	// Fill the channel
	ch.Send("first")
	fmt.Println("Sent 'first' (buffer full)")

	// Second send would block, so do it in goroutine
	done := make(chan bool)
	go func() {
		ch.Send("second") // blocks here until receive
		fmt.Println("Sent 'second' (unblocked)")
		done <- true
	}()

	time.Sleep(100 * time.Millisecond) // ensure goroutine is blocked
	fmt.Println("Receiver about to receive...")

	val := ch.Receive()
	fmt.Printf("Received: %s\n", val)

	<-done
	fmt.Println("Done!")

}
