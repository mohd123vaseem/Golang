package main

import (
	"fmt"
	"net/http"
	"sync"
)

var wg sync.WaitGroup // usually created as a pointer in production

func main() {
	websitelist := []string{
		"https://lco.dev",
		"https://go.dev",
		"https://google.com",
		"https://fb.com",
		"https://github.com",
	}

	for _, web := range websitelist {
		go getStatusCode(web)
		wg.Add(1)
	}

	wg.Wait()
}

func getStatusCode(endpoint string) {
	defer wg.Done()//it runs jsut before the func return bcoz of defer

	res, err := http.Get(endpoint)

	if err != nil {
		fmt.Println("Dead endpoint")
	} else {
		fmt.Printf("%d status code for %s\n", res.StatusCode, endpoint)
	}
}

/*## Go WaitGroup (`sync.WaitGroup`)

### What is it?
A `WaitGroup` is used to make the main goroutine wait until a group of goroutines finishes execution.

It prevents the program from exiting before concurrent tasks complete.

### Three Important Functions

| Function | Purpose |
|---|---|
| `wg.Add(n)` | Increases the counter by `n`. |
| `wg.Done()` | Decreases the counter by 1. |
| `wg.Wait()` | Blocks until the counter becomes 0. |

### How It Works

1. `wg.Add(1)` – Register a task before starting its goroutine.
2. `go func()` – Launch a goroutine.
3. `defer wg.Done()` – Decrement the counter when the goroutine finishes.
4. `wg.Wait()` – Block until the counter reaches zero.

### Important Points

- A WaitGroup does **not** control the execution order of goroutines.
- Goroutines still execute concurrently.
- Always call `Add()` before launching the goroutine.
- Use `defer wg.Done()` to ensure `Done()` executes even when the function returns early.
- A WaitGroup is generally passed using a pointer when shared across functions. Never copy a WaitGroup after first use.

**Mental Model:** `Add()` = Register tasks | `Done()` = Task finished | `Wait()` = Wait for everyone.
*/