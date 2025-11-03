# Race Condition Demo

It's a little dull, but wanted to demonstrate anyway. Bare with me. 

This program demonstrates a race condition where two goroutines concurrently read and modify a shared variable without synchronization. Both goroutines check if there are enough servers before removing them, but the check and update are not atomic, allowing both to proceed and potentially result in negative server counts.

To properly test the race condition, run `go run -race main.go` which will detect the data race even when the output appears correct. Running `go run main.go` multiple times may occasionally show incorrect results like negative server counts due to the artificial delay widening the race window.
