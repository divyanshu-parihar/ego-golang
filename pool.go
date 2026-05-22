package main

import (
	"fmt"
	"sync"
)

func WorkerPool() {

	var wg sync.WaitGroup
	fmt.Println("Running the worker pools")
	eventChan := make(chan string, 50)
	go func() {
		for i := range 100000 {
			email := fmt.Sprintf("person%d@gmail.com", i)
			eventChan <- email
		}
		close(eventChan)
	}()

	for w := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for email := range eventChan {
				fmt.Printf("Print the email from the event : %s by %d\n", email, w)
			}
		}()
	}
	wg.Wait()
	fmt.Println("All workers finished successfully.")
}
