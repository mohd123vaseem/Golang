package main

import (
	"fmt"
	"sync"
)

/*
Why mutex helps : 
With 1000 goroutines running at the same time, two of them can read 5 together, both add 1, and both write 6. 
Two increments happened but the count went up by only one, so that update is lost. Lose a few dozen of those and you get 965 instead of 1000.
*/

func main() {
	count := 0
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Start 1,000 goroutines
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()

			mu.Lock()   // Lock so no one else can touch 'count'
			count++     // Safely add 1
			mu.Unlock() // Unlock so the next goroutine can take its turn
		}()
	}

	wg.Wait()                          // Wait for all goroutines to finish
	fmt.Println("Final count:", count) // Always prints 1000.Without mutex you might not get 1000 everytime.
}

//TO check if your code has race run it with this command : go run -race main.go ,this is the race flag
