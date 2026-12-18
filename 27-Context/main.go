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

    select{

	case<-time.After(5*time.Second):
		fmt.Println("Data fetched!")

	case<-ctx.Done():
		fmt.Println("Data Cancelled!")
		return

	}
    time.Sleep(5 * time.Second)

}

func main() {

	ctx , cancel := context.WithCancel(context.Background())

	wg.Add(1)
    go FetchData(ctx)

    time.Sleep(1 * time.Second)
	cancel()

    fmt.Println("Request cancelled!")
	wg.Wait()
}