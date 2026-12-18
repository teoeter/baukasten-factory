// Package app holds the orders of the shop: a customer places an order, the
// shop dispatches it, and the customer can cancel it before that.
package app

import (
	"errors"
	"fmt"
	"time"
)

// Amounts are in euro cents.
const (
	// MinimumOrderValue is what an order must be worth before delivery
	// costs (BR-001).
	MinimumOrderValue = 1000
	// DeliveryCost is added to the value of every order.
	DeliveryCost = 495
	// DeliveryTime is how long after the order the items arrive.
	DeliveryTime = 3 * 24 * time.Hour
)

var (
	// ErrPaymentDeclined says that the payment provider declined the
	// payment. The customer can place the order with another payment method.
	ErrPaymentDeclined = errors.New("the payment provider declined the payment")
	// ErrNotPaid says that the order cannot be dispatched yet (BR-002).
	ErrNotPaid = errors.New("the order is not paid")
	// ErrAlreadyDispatched says that the order cannot be cancelled any more
	// (BR-003). The customer returns the items instead.
	ErrAlreadyDispatched = errors.New("the order has already been dispatched: return the items instead")
)

// BelowMinimumError says how much is missing to the minimum order value.
type BelowMinimumError struct {
	Missing int
}

func (e *BelowMinimumError) Error() string {
	return fmt.Sprintf("the order is %d cents below the minimum order value", e.Missing)
}

// PaymentProvider collects money from the customer and returns it.
type PaymentProvider interface {
	// Collect reports whether the payment of amount with method was confirmed.
	Collect(method string, amount int) bool
	// Return gives amount back to the customer.
	Return(amount int)
}

// Item is one item of a basket.
type Item struct {
	Name  string
	Price int
}

// Status is where an order stands.
type Status string

const (
	Paid       Status = "paid"
	Dispatched Status = "dispatched"
	Cancelled  Status = "cancelled"
)

// Order is an order that the shop confirmed.
type Order struct {
	Status           Status
	Reserved         []Item
	Address          string
	TotalPrice       int
	ExpectedDelivery time.Time
}

// Value is what the items of a basket are worth before delivery costs.
func Value(basket []Item) int {
	value := 0
	for _, item := range basket {
		value += item.Price
	}
	return value
}

// TotalPrice is what the customer pays for a basket, including delivery.
func TotalPrice(basket []Item) int {
	return Value(basket) + DeliveryCost
}

// PlaceOrder confirms the order of a basket once the payment provider
// confirmed the payment of the total price. It reserves the items and states
// the expected delivery date.
func PlaceOrder(basket []Item, address, paymentMethod string, provider PaymentProvider, now time.Time) (*Order, error) {
	if missing := MinimumOrderValue - Value(basket); missing > 0 {
		return nil, &BelowMinimumError{Missing: missing}
	}
	total := TotalPrice(basket)
	if !provider.Collect(paymentMethod, total) {
		return nil, ErrPaymentDeclined
	}
	return &Order{
		Status:           Paid,
		Reserved:         append([]Item(nil), basket...),
		Address:          address,
		TotalPrice:       total,
		ExpectedDelivery: now.Add(DeliveryTime),
	}, nil
}

// Dispatch sends a paid order on its way to the customer.
func (o *Order) Dispatch() error {
	if o.Status != Paid {
		return ErrNotPaid
	}
	o.Status = Dispatched
	return nil
}

// Cancel releases the reserved items and returns the amount paid. An order
// that has been dispatched cannot be cancelled.
func (o *Order) Cancel(provider PaymentProvider) error {
	if o.Status == Dispatched {
		return ErrAlreadyDispatched
	}
	if o.Status == Cancelled {
		return nil
	}
	o.Reserved = nil
	provider.Return(o.TotalPrice)
	o.Status = Cancelled
	return nil
}
