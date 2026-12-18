# Go Context Package — Complete Notes

## 1. What is Context in Go?

The `context` package in Go manages the lifecycle of operations across goroutines and function calls.

It is primarily used for:

1. **Cancellation:** Notify operations when they should stop.
2. **Timeout:** Automatically cancel operations after a specified duration.
3. **Deadline:** Automatically cancel operations at a specific date and time.
4. **Request-scoped values:** Carry data associated with a request across function calls.

### Common use cases

- HTTP request handling.
- Database queries.
- External API calls.
- Background workers.
- Goroutine coordination.

**Important principle:** Context cancellation is cooperative. It notifies goroutines, but does not forcibly terminate them. Goroutines must check the context and decide to stop.

---

## 2. The `context.Context` Interface

`context.Context` is an interface provided by Go's standard library.

It exposes four important methods:

| Method | Purpose |
|---|---|
| `Deadline()` | Returns the deadline and whether one exists. |
| `Done()` | Returns a channel that signals cancellation. |
| `Err()` | Returns the reason for cancellation, or nil if not cancelled. |
| `Value(key)` | Retrieves a value associated with a key. |

---

## 3. context.Background()

### Definition

`context.Background()` returns an empty, non-nil root context.

```go
ctx := context.Background()
```

Properties:

- Has no deadline.
- Cannot be cancelled.
- Has no values.
- Usually used at the application's entry point.

Example:

```go
func main() {
    ctx := context.Background()

    process(ctx)
}

func process(ctx context.Context) {
    fmt.Println("Processing...")
}
```

### context.TODO()

`context.TODO()` also returns an empty, non-nil context.

```go
ctx := context.TODO()
```

Difference:

| Background | TODO |
|---|---|
| Used when we intentionally need a root context. | Used as a placeholder when we haven't decided which context to use. |
| Commonly used in `main()`. | Commonly used during development or refactoring. |

**Important:** Both have the same basic behaviour. The difference is their intended meaning.

### HTTP handler example

In an HTTP handler, use the request's context:

```go
func handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    process(ctx)
}
```

The request context is cancelled when the client connection closes, the request is cancelled, or the handler returns.

---

## 4. context.WithCancel()

### Definition

`context.WithCancel()` creates a child context that can be cancelled manually.

### Syntax

```go
ctx, cancel := context.WithCancel(parent)
```

It returns:

- `ctx`: The newly created child context.
### Important `cancel`: A function used to cancel that context. And releases rescources held by the context. 

### Example

```go
func main() {
    ctx, cancel := context.WithCancel(context.Background())

    go worker(ctx)

    time.Sleep(2 * time.Second)

    cancel()
}

func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Worker stopped")
            return

        default:
            fmt.Println("Working...")
            time.Sleep(500 * time.Millisecond)
        }
    }
}
```

### What happens?

1. We create a context using `WithCancel()`.
2. We start a worker goroutine.
3. The worker checks `ctx.Done()` repeatedly.
4. After two seconds, `cancel()` is called.
5. The context is cancelled.
6. Its `Done()` channel is closed.
7. The worker detects cancellation and returns.

### Important properties

- Calling `cancel()` cancels the context.
- Cancelling a parent also cancels its child contexts.
- Cancelling a context does not forcibly terminate goroutines.
- Calling `cancel()` multiple times is safe.
- Use `defer cancel()` to release resources when the operation finishes.

---

## 5. Understanding ctx.Done()

This is one of the most important concepts in Go context.

### What is Done()?

`ctx.Done()` is a method that returns a channel.

Its return type is:

```go
<-chan struct{}
```

This means it returns a receive-only channel.

```go
done := ctx.Done()
```

You can receive from this channel, but you cannot send values into it.

### What does `<-ctx.Done()` mean?

```go
<-ctx.Done()
```

It means:

**Wait until the Done channel is closed.**

Initially, if the context is active, the channel is open. Receiving from it blocks.

When `cancel()` is called:

- The context gets cancelled.
- The Done channel gets closed.
- The blocked receiver gets unblocked.
- The goroutine continues execution.

### Does cancel() send a value into the channel?

No.

`cancel()` does not send `true`, `false`, or any other value.

Instead, it closes the channel.

Closing a channel is itself a notification mechanism in Go.

### Receiving from a closed channel never blocks

Consider:

```go
ch := make(chan int)

close(ch)

value := <-ch

fmt.Println(value)
```

Output:

```text
0
```

Why?

- The channel is closed.
- There are no buffered values left.
- Go immediately returns the zero value of the channel's element type.
- It does not wait for another sender.

For example:

| Channel type | Zero value |
|---|---|
| `chan int` | `0` |
| `chan string` | `""` |
| `chan bool` | `false` |

To distinguish an actual received value from a closed, empty channel:

```go
value, ok := <-ch

if !ok {
    fmt.Println("Channel is closed")
}
```

- `ok == true`: A value was received normally.
- `ok == false`: The channel is closed and empty.

### How is this useful with context?

```go
go func() {
    <-ctx.Done()
    fmt.Println("Cancellation detected")
}()
```

The goroutine waits until the context is cancelled.

When `cancel()` closes the channel, the goroutine resumes.

---

## 6. Understanding select with ctx.Done()

The `select` statement lets a goroutine wait on multiple channel operations.

### Example 1: Waiting for cancellation

```go
select {
case <-ctx.Done():
    fmt.Println("Cancelled")
}
```

This blocks until the context is cancelled.

### Example 2: Using default

```go
select {
case <-ctx.Done():
    fmt.Println("Cancelled")

default:
    fmt.Println("Doing other work")
}
```

How it works:

1. Go checks whether `ctx.Done()` is ready.
2. If yes, the cancellation case executes.
3. Otherwise, `default` executes immediately.

**Important:** `default` does not repeatedly check the channel. It executes once whenever execution reaches this select statement and no communication case is ready.

### Example 3: Repeatedly checking cancellation

To check repeatedly, put the select inside a loop:

```go
func worker(ctx context.Context) {
    for {
        select {
        case <-ctx.Done():
            fmt.Println("Worker stopped")
            return

        default:
            fmt.Println("Working...")
            time.Sleep(time.Second)
        }
    }
}
```

### Three important patterns

| Code | Behaviour |
|---|---|
| `select { case <-ctx.Done(): }` | Waits for cancellation. |
| `select { case <-ctx.Done(): default: }` | Checks once without blocking. |
| `for { select { case <-ctx.Done(): default: } }` | Repeatedly checks, but can consume CPU unnecessarily. |

### What is busy waiting?

Consider:

```go
for {
    select {
    case <-ctx.Done():
        return
    default:
    }
}
```

This loop repeatedly checks the context without doing useful work or blocking.

It can consume a lot of CPU.

This is called **busy waiting**.

Avoid it in normal application code.

### Important: Context cannot interrupt a running function

Consider:

```go
for {
    select {
    case <-ctx.Done():
        return

    default:
        processJob()
    }
}
```

Suppose:

- `processJob()` takes 10 seconds.
- Context gets cancelled after 2 seconds.

The goroutine will not automatically stop at 2 seconds.

Execution:

| Time | Event |
|---|---|
| 0s | Select checks context. |
| 0s | `processJob()` starts. |
| 2s | Context gets cancelled. |
| 2–10s | `processJob()` continues running. |
| 10s | Function finishes. |
| 10s | Loop repeats and detects cancellation. |

**Why?**

Because Go's select only checks its cases when execution reaches the select statement. It cannot interrupt an arbitrary function that is already executing.

### Making the operation cancellation-aware

```go
func processJob(ctx context.Context) error {
    select {
    case <-time.After(10 * time.Second):
        fmt.Println("Job completed")
        return nil

    case <-ctx.Done():
        fmt.Println("Job cancelled")
        return ctx.Err()
    }
}
```

Now the operation can respond to cancellation while waiting.

**Takeaway:** Every function that needs to respond to cancellation must cooperate by checking or using the context.

---

## 7. context.WithTimeout()

### Definition

`context.WithTimeout()` creates a child context that automatically gets cancelled after a specified duration.

### Syntax

```go
ctx, cancel := context.WithTimeout(parent, duration)
```

### Example

```go
func main() {
    ctx, cancel := context.WithTimeout(
        context.Background(),
        3*time.Second,
    )
    defer cancel()

    select {
    case <-time.After(10 * time.Second):
        fmt.Println("Operation completed")

    case <-ctx.Done():
        fmt.Println("Operation cancelled:", ctx.Err())
    }
}
```

Output after approximately 3 seconds:

```text
Operation cancelled: context deadline exceeded
```

### How it works

1. We create a context with a 3-second timeout.
2. The operation would take 10 seconds.
3. After 3 seconds, the context automatically gets cancelled.
4. The Done channel gets closed.
5. The cancellation case executes.

### Two ways to cancel

A timeout context can be cancelled in two ways:

1. Automatically when the timeout expires.
2. Manually by calling `cancel()`.

### Why use defer cancel()?

```go
ctx, cancel := context.WithTimeout(
    context.Background(),
    5*time.Second,
)
defer cancel()
```

Suppose the operation completes after 2 seconds.

We don't need to keep the context's timer active for the remaining 3 seconds.

Calling `cancel()` releases resources associated with the context.

### Parent and child timeout

```go
parent, cancelParent := context.WithTimeout(
    context.Background(),
    10*time.Second,
)
defer cancelParent()

child, cancelChild := context.WithTimeout(
    parent,
    5*time.Second,
)
defer cancelChild()
```

The child has a 5-second timeout, while the parent has a 10-second timeout.

The child gets cancelled after 5 seconds.

But if the parent gets cancelled after 3 seconds, the child also gets cancelled after 3 seconds.

**A child context cannot outlive its parent's cancellation or deadline.**

---

## 8. context.WithDeadline()

### Definition

`context.WithDeadline()` creates a child context that automatically gets cancelled at a specific date and time.

### Syntax

```go
ctx, cancel := context.WithDeadline(parent, deadline)
```

### Example

```go
deadline := time.Now().Add(5 * time.Second)

ctx, cancel := context.WithDeadline(
    context.Background(),
    deadline,
)
defer cancel()

select {
case <-time.After(10 * time.Second):
    fmt.Println("Operation completed")

case <-ctx.Done():
    fmt.Println("Operation cancelled:", ctx.Err())
}
```

Output:

```text
Operation cancelled: context deadline exceeded
```

### WithTimeout vs WithDeadline

| WithTimeout | WithDeadline |
|---|---|
| Takes a duration. | Takes a specific time. |
| `5 * time.Second` | `time.Now().Add(5 * time.Second)` |
| Automatically cancels after the duration. | Automatically cancels when the specified time arrives. |

Both support manual cancellation and return a cancel function.

---

## 9. Context Propagation

### Definition

Context propagation means passing the same context from one function to another so that cancellation, deadlines and request-scoped values flow through the entire operation.

### Real-world backend example

Imagine a user sends an HTTP request.

Your backend performs these operations:

1. Fetch user information from PostgreSQL.
2. Call an external payment API.
3. Save the payment result in PostgreSQL.

If the client disconnects, we generally want unnecessary operations to stop.

### Example

HTTP handler:

```go
func Handler(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    userService := UserService{}

    err := userService.ProcessPayment(ctx, 101)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
}
```

Service:

```go
type UserService struct{}

func (s UserService) ProcessPayment(
    ctx context.Context,
    userID int,
) error {

    user, err := getUser(ctx, userID)
    if err != nil {
        return err
    }

    return callPaymentAPI(ctx, user)
}
```

Database function:

```go
func getUser(
    ctx context.Context,
    userID int,
) (User, error) {

    var user User

    err := db.QueryRowContext(
        ctx,
        "SELECT id, name FROM users WHERE id = $1",
        userID,
    ).Scan(&user.ID, &user.Name)

    return user, err
}
```

The payment API function should also accept and use `ctx`, for example with `http.NewRequestWithContext()`.

### Execution flow

```text
HTTP Request
     |
     v
HTTP Handler
     |
     | r.Context()
     v
User Service
     |
     +-----------> PostgreSQL
     |
     +-----------> Payment API
```

If the request context gets cancelled:

1. The handler's context reflects cancellation.
2. The service receives the same context.
3. Database and payment operations receive it too.
4. Operations that support cancellation can stop.

### Important rules

1. Pass `context.Context` as the first parameter of functions that need it.
2. Conventionally name the parameter `ctx`.
3. Avoid creating a new `context.Background()` inside every function because it breaks the cancellation chain.
4. Don't store request contexts in structs. Pass them explicitly to methods.
5. Pass the context to context-aware APIs, such as `QueryContext()` and `NewRequestWithContext()`.

### Incorrect example

```go
func ProcessPayment(ctx context.Context) error {
    return callPaymentAPI(context.Background())
}
```

**Problem:** `Background()` creates an unrelated context. The payment API won't inherit the original request's cancellation or deadline.

Correct:

```go
func ProcessPayment(ctx context.Context) error {
    return callPaymentAPI(ctx)
}
```

---

## 10. context.WithValue()

### Definition

`context.WithValue()` allows you to attach request-scoped data to a context and retrieve it later in functions down the call chain.

### Syntax

```go
ctx := context.WithValue(parent, key, value)
```

It accepts three arguments:

- `parent`: Existing context.
- `key`: Identifier used to retrieve the value.
- `value`: Data to store.

### Example

```go
func main() {
    ctx := context.Background()

    ctx = context.WithValue(ctx, "userID", 101)

    processRequest(ctx)
}

func processRequest(ctx context.Context) {
    userID := ctx.Value("userID")

    fmt.Println("Processing request for user:", userID)
}
```

Output:

```text
Processing request for user: 101
```

### Context values are inherited

Child contexts can access values stored in their parent contexts.

```go
parent := context.WithValue(
    context.Background(),
    "userID",
    101,
)

child, cancel := context.WithTimeout(
    parent,
    5*time.Second,
)
defer cancel()

fmt.Println(child.Value("userID"))
```

Output:

```text
101
```

### Avoid using strings as context keys

This works:

```go
context.WithValue(ctx, "userID", 101)
```

But Go recommends using custom key types to prevent accidental collisions.

Better approach:

```go
type contextKey string

const userIDKey contextKey = "userID"

func main() {
    ctx := context.WithValue(
        context.Background(),
        userIDKey,
        101,
    )

    userID := ctx.Value(userIDKey)

    fmt.Println(userID)
}
```

For reusable packages, use an unexported custom key type.

### What should be stored in context?

Common examples:

- User ID from authentication middleware.
- Request ID for tracing.
- Trace ID for distributed tracing.
- Correlation ID for logging.

### What should NOT be stored?

Avoid using context as general-purpose storage for:

- Database connections.
- Large application objects.
- General application configuration.
- Optional function parameters.
- Data that should be passed explicitly as function arguments.

**Takeaway:** Context values should be request-scoped data, not a replacement for normal function parameters.

---

## 11. Summary of Context Functions

| Function | Purpose | Automatic cancellation |
|---|---|---|
| `context.Background()` | Creates a root context. | No |
| `context.TODO()` | Placeholder root context. | No |
| `context.WithCancel()` | Manual cancellation. | No |
| `context.WithTimeout()` | Cancellation after a duration. | Yes |
| `context.WithDeadline()` | Cancellation at a specific time. | Yes |
| `context.WithValue()` | Stores request-scoped values. | No |

---

## 12. Important Context Error Values

The `ctx.Err()` method tells us why a context was cancelled.

Two important errors:

```go
context.Canceled
context.DeadlineExceeded
```

| Error | Meaning |
|---|---|
| `context.Canceled` | Context was manually cancelled or inherited cancellation. |
| `context.DeadlineExceeded` | Context's deadline or timeout expired. |
| `nil` | Context is still active. |

Example:

```go
select {
case <-ctx.Done():
    if ctx.Err() == context.Canceled {
        fmt.Println("Manually cancelled")
    }

    if ctx.Err() == context.DeadlineExceeded {
        fmt.Println("Deadline exceeded")
    }
}
```

---

## 13. Quick Revision — Interview Important

1. Context manages cancellation, deadlines, timeouts and request-scoped values.
2. `context.Context` is an interface.
3. `context.Background()` creates a root context.
4. `context.TODO()` is a placeholder when the appropriate context isn't known yet.
5. `WithCancel()` returns a child context and a cancel function.
6. `WithTimeout()` accepts a duration.
7. `WithDeadline()` accepts a specific time.
8. `WithValue()` carries request-scoped data.
9. `ctx.Done()` returns a receive-only channel.
10. Calling `cancel()` closes the Done channel.
11. Receiving from a closed channel never blocks.
12. `ctx.Err()` tells us why a context was cancelled.
13. Cancellation is cooperative; Go does not forcibly kill goroutines.
14. A child context inherits its parent's cancellation and deadline.
15. Context propagation means passing the same context through the call chain.
16. Pass context as the first function argument.
17. Use `defer cancel()` to release resources.
18. Don't use `context.Background()` inside a request's execution chain when you should propagate the existing context.

---

## 14. Standard Library Imports

Common imports when working with context:

```go
import (
    "context"
    "fmt"
    "net/http"
    "time"
)
```

For database operations, the relevant database package may also be needed.

**Final mental model:**

Think of context as a cancellation and request-information mechanism that travels through your backend's function calls and goroutines. It lets different parts of your application know when an operation should stop and carries relevant request-scoped information along the way.