
package main

import "fmt"

// 1. Define interface
type PaymentMethod interface {
	Pay()
	Refund()
}

// 2. Define structs
type UPI struct{}

type CreditCard struct{}

// 3. Implement methods for UPI
func (u UPI) Pay() {
	fmt.Println("Paying through UPI")
}

func (u UPI) Refund() {
	fmt.Println("Refunding UPI payment")
}

// 4. Implement methods for CreditCard
func (c CreditCard) Pay() {
	fmt.Println("Paying through Credit Card")
}
// func (c CreditCard) Refund() {
// 	fmt.Println("Paying through Credit Card")
// }

// 5. Function accepting interface
func ProcessPayment(p PaymentMethod) {
	p.Pay()
	
}

func ProcessRefund(r PaymentMethod)  {
	r.Refund()
}

func main() {
	upi := UPI{}
	card := CreditCard{}

	ProcessPayment(upi)
	ProcessPayment(card)

	// This will NOT compile because CreditCard
	// does not implement the Refund() method.
	// ProcessPayment(card)
}
