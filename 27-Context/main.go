package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

var wg sync.WaitGroup

func FetchData(ctx context.Context) {
	defer wg.Done()

	fmt.Println("Fetching data...")

	select {
	case <-time.After(5 * time.Second):
		fmt.Println("Data fetched!")

	case <-ctx.Done():
		fmt.Println("Data Cancelled!")
		return
	}

	time.Sleep(5 * time.Second)
}

func processJob(ctx2 context.Context) {
	defer wg.Done()

	fmt.Println("Job Processing started...")

	for i := 0; i < 100; i++ {
		select {
		case <-ctx2.Done():
			fmt.Println("ctx2 Context was Cancelled")
			return

		case <-time.After(10 * time.Second):
			fmt.Println("ProcessJob completed")

		}
	}
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ctx2, cancelCtx2 := context.WithTimeout(ctx, 9*time.Second)
	defer cancelCtx2()

	wg.Add(2)

	go FetchData(ctx)
	go processJob(ctx2)

	time.Sleep(11 * time.Second)

	cancel()

	fmt.Println("All Request cancelled!")

	wg.Wait()
}
