# Interfaces in Go

## 1. What is an Interface?

An interface defines a set of methods that a type must implement to satisfy that interface.

- It defines **what a type should be able to do**, not how it does it.
- Interfaces provide abstraction and polymorphism.
- Go uses **implicit interface implementation**. There is no `implements` keyword.

## 2. Defining an Interface

Use the `type` and `interface` keywords.

```go
type Speaker interface {
    Speak()
}
```

Here:
- `Speaker` is the interface name.
- `Speak()` is the method required by the interface.
- Any type implementing `Speak()` automatically satisfies `Speaker`.

## 3. Implementing an Interface

Consider two structs:

```go
type Dog struct {
    Name string
}

type Human struct {
    Name string
}
```

Implement the required method for both structs:

```go
func (d Dog) Speak() {
    fmt.Println("Woof!")
}

func (h Human) Speak() {
    fmt.Println("Hello!")
}
```

Both `Dog` and `Human` satisfy the `Speaker` interface because both implement its required `Speak()` method.

**Important:** We never explicitly declared that Dog or Human implements Speaker. Go determines this automatically.

## 4. Using an Interface

An interface can be used as a function parameter.

```go
func MakeItSpeak(s Speaker) {
    s.Speak()
}

func main() {
    dog := Dog{Name: "Tommy"}
    human := Human{Name: "John"}

    MakeItSpeak(dog)
    MakeItSpeak(human)
}
```

Output:

```text
Woof!
Hello!
```

The same function accepts both `Dog` and `Human` because both satisfy the `Speaker` interface.

## 5. How Does Go Determine Whether a Type Satisfies an Interface?

Go follows one simple rule:

**A concrete type must implement ALL methods declared in the interface, with matching method signatures.**

Example:

```go
type PaymentMethod interface {
    Pay()
    Refund()
}
```

This interface requires two methods:
- `Pay()`
- `Refund()`

### UPI implementation

```go
type UPI struct{}

func (u UPI) Pay() {
    fmt.Println("UPI payment")
}

func (u UPI) Refund() {
    fmt.Println("UPI refund")
}
```

UPI satisfies `PaymentMethod` because it implements both methods.

### CreditCard implementation

```go
type CreditCard struct{}

func (c CreditCard) Pay() {
    fmt.Println("Card payment")
}
```

CreditCard does NOT satisfy `PaymentMethod` because it is missing `Refund()`.

### Important rules

1. All interface methods must be implemented.
2. Method names must match.
3. Parameter types and return types must match.
4. A method with a different signature does not satisfy the requirement.

For example:

```go
type Speaker interface {
    Speak()
}
```

This satisfies the interface:

```go
func (d Dog) Speak() {}
```

But this does not:

```go
func (d Dog) Speak(name string) {}
```

Because `Speak()` and `Speak(string)` are different method signatures.

Go's compiler checks interface satisfaction at compile time when a concrete type is used where an interface is required.

## 6. How Can an Interface Hold Different Struct Values?

This is one of the most important concepts in Go.

An interface variable can hold a value of any concrete type that satisfies that interface.

Example:

```go
type PaymentMethod interface {
    Pay()
}

type UPI struct{}

func (u UPI) Pay() {
    fmt.Println("UPI payment")
}

type CreditCard struct{}

func (c CreditCard) Pay() {
    fmt.Println("Card payment")
}

func main() {
    var p PaymentMethod

    p = UPI{}
    p.Pay()

    p = CreditCard{}
    p.Pay()
}
```

Output:

```text
UPI payment
Card payment
```

### How does this work?

Conceptually, an interface value contains two things:

1. **Dynamic type:** The actual concrete type stored in the interface.
2. **Dynamic value:** The actual value stored in the interface.

For example:

When:

```go
p = UPI{}
```

The interface holds:

```text
Dynamic Type  = UPI
Dynamic Value = UPI{}
```

When:

```go
p = CreditCard{}
```

The interface holds:

```text
Dynamic Type  = CreditCard
Dynamic Value = CreditCard{}
```

The interface variable can hold either type because both satisfy its method requirements.

## 7. Complete Payment System Example

```go
package main

import "fmt"

// Interface
type PaymentMethod interface {
    Pay()
    Refund()
}

// Structs
type UPI struct{}
type CreditCard struct{}

// UPI methods
func (u UPI) Pay() {
    fmt.Println("Paying through UPI")
}

func (u UPI) Refund() {
    fmt.Println("Refunding UPI payment")
}

// CreditCard methods
func (c CreditCard) Pay() {
    fmt.Println("Paying through Credit Card")
}

func (c CreditCard) Refund() {
    fmt.Println("Refunding Credit Card payment")
}

// Function accepting interface
func ProcessPayment(p PaymentMethod) {
    p.Pay()
    p.Refund()
}

func main() {
    upi := UPI{}
    card := CreditCard{}

    ProcessPayment(upi)
    ProcessPayment(card)
}
```

Output:

```text
Paying through UPI
Refunding UPI payment
Paying through Credit Card
Refunding Credit Card payment
```

Notice that `ProcessPayment()` works with both types without needing separate functions.

## 8. Why Do We Need Interfaces?

Interfaces are useful when different concrete types need to be handled through a common behaviour.

### A. Polymorphism

Different types can be used through the same interface.

```go
func ProcessPayment(p PaymentMethod) {
    p.Pay()
}
```

The function can accept UPI, CreditCard, or any other type satisfying `PaymentMethod`.

### B. Loose Coupling

Your business logic does not need to depend on a specific concrete implementation.

For example, a service can depend on a `UserRepository` interface instead of directly depending on PostgreSQL.

### C. Extensibility

You can introduce new implementations without changing existing functions that depend on the interface.

### D. Testing

You can create mock implementations of interfaces to test business logic without requiring actual databases or external services.

**Important:** Interfaces are not mandatory whenever multiple structs have the same methods. If direct method calls are sufficient, you do not need an interface.

## 9. Value Receivers vs Pointer Receivers

Interface satisfaction also depends on the method set of a type.

Consider:

```go
type Speaker interface {
    Speak()
}

type Dog struct{}
```

### Value receiver

```go
func (d Dog) Speak() {}
```

Both `Dog` and `*Dog` satisfy `Speaker`.

### Pointer receiver

```go
func (d *Dog) Speak() {}
```

Only `*Dog` satisfies `Speaker`, not `Dog`.

Example:

```go
var s Speaker

s = &Dog{} // Works
s = Dog{}  // Compile-time error
```

This distinction is important when implementing interfaces with pointer receivers.

## 10. Empty Interface (`any`)

An empty interface has no methods.

```go
interface{}
```

Since it requires no methods, every type satisfies it.

Go also provides the alias `any`:

```go
func PrintValue(v any) {
    fmt.Println(v)
}
```

You can pass different types:

```go
PrintValue(10)
PrintValue("Hello")
PrintValue(true)
PrintValue(UPI{})
```

However, an `any` value does not expose type-specific methods directly. You need a type assertion, type switch, or another mechanism to inspect its concrete value.

## 11. Type Assertion

A type assertion lets you retrieve the concrete value stored inside an interface.

Syntax:

```go
value, ok := interfaceVariable.(ConcreteType)
```

Example:

```go
var p PaymentMethod = UPI{}

upi, ok := p.(UPI)

if ok {
    fmt.Println("UPI value:", upi)
}
```

- `upi` contains the concrete UPI value.
- `ok` indicates whether the assertion succeeded.
- Using the comma-ok form avoids a panic when the assertion fails.

## 12. Type Switch

A type switch allows you to check which concrete type an interface currently holds.

```go
func Process(p PaymentMethod) {
    switch v := p.(type) {
    case UPI:
        fmt.Println("UPI selected", v)

    case CreditCard:
        fmt.Println("Credit card selected", v)

    default:
        fmt.Println("Unknown payment method")
    }
}
```

This is useful when you genuinely need type-specific behaviour. Otherwise, prefer calling the interface methods directly.

## 13. Real-World Backend Example: Repository Pattern

Suppose you are building a backend service that fetches users from a database.

Define a repository interface:

```go
type UserRepository interface {
    GetUser(id int) (User, error)
}
```

Now different implementations can satisfy it:

- PostgreSQL repository
- MySQL repository
- Mock repository for testing

Your business logic can depend on the interface:

```go
type UserService struct {
    Repo UserRepository
}

func (s UserService) GetUser(id int) (User, error) {
    return s.Repo.GetUser(id)
}
```

The UserService does not need to know how the repository fetches the user.

This makes it easier to change implementations and test the business logic independently.

## 14. Important Differences: Go vs Other Languages

| Concept | Go | Java |
|---|---|---|
| Interface implementation | Implicit | Explicit `implements` |
| Interface declaration | `type X interface {}` | `interface X {}` |
| Multiple interfaces | Automatically satisfied if methods match | Explicitly declared |
| Empty interface | `any` | No direct equivalent |
| Methods | Defined separately with receivers | Defined inside classes |

## 15. Quick Revision

| Concept | Meaning |
|---|---|
| Interface | Defines required methods |
| Interface satisfaction | A type implements all required methods |
| Implicit implementation | No `implements` keyword needed |
| Polymorphism | Different types used through one interface |
| Interface variable | Can hold values of different satisfying types |
| Dynamic type | Actual concrete type stored in an interface |
| Dynamic value | Actual value stored in an interface |
| Type assertion | Extracts a concrete value from an interface |
| Type switch | Checks the concrete type stored in an interface |
| `any` | Alias for the empty interface |
| Pointer receiver | Affects which types satisfy an interface |

## 16. Key Takeaways

1. An interface defines a set of methods.
2. A concrete type satisfies an interface by implementing all its required methods.
3. Go uses implicit interface implementation.
4. An interface variable can hold different concrete types that satisfy it.
5. The actual concrete type determines which method implementation gets called.
6. Interfaces help achieve abstraction, polymorphism, loose coupling, and easier testing.
7. Do not create interfaces unnecessarily. Use them when you need a common abstraction.
8. Go interfaces are particularly important in backend development, especially for repositories, services, HTTP handlers, and testing.