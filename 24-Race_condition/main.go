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

	RW_Func()
}

//TO check if your code has race run it with this command : go run -race main.go ,this is the race flag


func RW_Func() {
	var rw sync.RWMutex
	data := "initial"

	// Writer: exclusive lock
	rw.Lock()
	data = "updated"
	rw.Unlock()

	// Reader: shared read lock (multiple readers can run concurrently)
	rw.RLock()
	fmt.Println("Read value:", data)
	rw.RUnlock()
}

/*
Multiple Readers Allowed (RLock() / RUnlock()): Many goroutines can hold a read lock at the exact same time, as long as no writer is currently modifying the data [00:16:43].

Exclusive Writer (Lock() / Unlock()): When a goroutine needs to write (score = append(...), updating a map/config), it waits for active readers to finish and 
then gets exclusive access—blocking both other writers and all readers until Unlock() is called
*/