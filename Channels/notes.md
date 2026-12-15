
1. **Sending (`ch <- value`) on an unbuffered channel:**
   - Blocks until another goroutine is ready to receive the value.
   - If no goroutine receives it, the sender remains blocked, potentially causing a deadlock if all goroutines are waiting.

func main() {
	ch := make(chan int) // Unbuffered channel (capacity 0)

	❌ Deadlock: `ch <- 5` waits for a receiver on another goroutine,
	so `main` never reaches `<-ch` on the next line.
	ch <- 5
	fmt.Println(<-ch)
}

2. **Sending (`ch <- value`) on a buffered channel (`make(chan int, N)`):**
   - Can accept up to `N` values without requiring a receiver to read them immediately.
   - Blocks once the buffer is full.

3. **Receiving (`<-ch`) on an open channel:**
   - Blocks when no values are available to read.
   - Waits until a sender provides a value.

4. **Receiving (`<-ch`) on a closed channel:**
   - Does not block.
   - Once all buffered values are drained, it immediately returns the type's zero value (e.g., `0` for `int`) along with `ok == false`.


The most important concept
Remember these three things:
   Situation	   |    What happens?
Receiver runs first|Waits until sender provides a value
Sender runs first  |(buffered channel)	Values accumulate in the buffer
Sender runs first  |(unbuffered channel)	Sender waits until receiver receives

### 1. Actual deadlock (your example)

```go
func main() {
    ch := make(chan int)

    ch <- 5
    fmt.Println(<-ch)
}
```

**Execution:**

1. `main` tries to send `5`.
2. Because the channel is unbuffered, sending blocks until a receiver is ready.
3. But `main` cannot reach the receiving statement because it's blocked.
4. No other goroutine exists to receive the value.

**Result:** Deadlock

### 2. Sender runs first, but no deadlock

```go
func main() {
    ch := make(chan int)

    go func() {
        ch <- 5
        fmt.Println("Sent")
    }()

    fmt.Println(<-ch)
}
```

**Execution:**

1. Sender starts and attempts to send `5`.
2. Sender blocks until a receiver is ready.
3. Main goroutine reaches `<-ch`.
4. Receiver and sender synchronize; the value is transferred.
5. Both goroutines continue.

**Result:** No deadlock