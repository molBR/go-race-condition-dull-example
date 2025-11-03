package main

import (
	"fmt"
	"sync"
	"time"
)

var (
	serverCount = 100 // Total servers running
)

func removeServers(amount int, wg *sync.WaitGroup) {
	defer wg.Done()

	// PROBLEM: Reading and writing are separate operations
	if serverCount >= amount {
		// Another goroutine might change serverCount right here!
		time.Sleep(10 * time.Millisecond) // Artificial delay to make race more visible
		serverCount = serverCount - amount
		fmt.Printf("Removed %d servers, %d remaining\n", amount, serverCount)
	}
}

func main() {
	var wg sync.WaitGroup

	fmt.Printf("Starting with %d servers\n", serverCount)

	// Two administrators try to remove servers at the same time
	wg.Add(2)
	go removeServers(60, &wg) // Admin 1 tries to remove 60
	go removeServers(60, &wg) // Admin 2 tries to remove 60

	wg.Wait()
	fmt.Printf("Final server count: %d\n", serverCount)
}
