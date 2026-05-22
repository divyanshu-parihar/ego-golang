package main

//Write a program where 1,000 goroutines increment a shared integer variable.
import (
	"fmt"
	"sync"
)

type sharedState struct {
	variable int
	mu       sync.RWMutex
}

func SharedStateIncrementRun() {

	fmt.Println("Write a program where 1,000 goroutines increment a shared integer variable.")

	var state sharedState
	var wg sync.WaitGroup
	for i := 0; i < 10000; i++ {
		wg.Add(1)
		go func() {
			state.mu.Lock()
			state.variable += 1
			fmt.Printf("Value %d\n", state.variable)
			defer state.mu.Unlock()
			wg.Done()
		}()
	}
	wg.Wait()
	fmt.Println("Done with the sync increment of the value")
}
