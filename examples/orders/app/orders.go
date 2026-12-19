package app

import (
	"errors"
	"fmt"
	"time"
)

// MinimumOrderCents is the minimum order value before delivery costs (BR-001): 10 euros.
const MinimumOrderCents = 1000

// DeliveryCents is the fixed delivery price: 4.90 euros.
const DeliveryCents = 490

// DeliveryDays is the number of days between the order and the expected delivery.
const DeliveryDays = 3

// Limits on a price, a quantity and an order total. They only keep the sums far from integer overflow.
const (
	maxPriceOrQuantity = 1 << 20
	maxOrderCents      = 1 << 40
)

// Status of an order.
type Status string

// The states of an order.
const (
	StatusPaid       Status = "paid"
	StatusCancelled  Status = "cancelled"
	StatusDispatched Status = "dispatched"
)

var (
	// ErrEmptyBasket is returned when the basket holds no item.
	ErrEmptyBasket = errors.New("the basket holds no item")
	// ErrInvalidItem is returned when an item has no name, no quantity or a negative price.
	ErrInvalidItem = errors.New("an item needs a name, a quantity of at least one and a price")
	// ErrNoPaymentMethod is returned when the customer names no payment method.
	ErrNoPaymentMethod = errors.New("a payment method is needed")
	// ErrDeclined is returned by a PaymentProvider when it declines a payment.
	ErrDeclined = errors.New("the payment was declined")
	// ErrAllPaymentMethodsDeclined is returned when every payment method was declined.
	ErrAllPaymentMethodsDeclined = errors.New("the payment was declined: choose another payment method")
	// ErrPaymentFailed is returned when the payment provider fails for another reason than a decline.
	ErrPaymentFailed = errors.New("the payment could not be taken")
	// ErrRefundFailed is returned when the refund could not be made.
	ErrRefundFailed = errors.New("the refund could not be made")
	// ErrAlreadyCancelled is returned when the order was cancelled before.
	ErrAlreadyCancelled = errors.New("the order is already cancelled")
	// ErrDispatched is returned when a dispatched order is cancelled (BR-003).
	ErrDispatched = errors.New("the order is dispatched and cannot be cancelled: return the items instead")
	// ErrUnknownOrder is returned when no order has the given id.
	ErrUnknownOrder = errors.New("no such order")
)

// BelowMinimumError says how much is missing to reach the minimum order value (BR-001).
type BelowMinimumError struct {
	MissingCents int
}

func (e *BelowMinimumError) Error() string {
	return fmt.Sprintf("the order is worth less than the minimum order value: %d.%02d euros are missing",
		e.MissingCents/100, e.MissingCents%100)
}

// ErrBelowMinimum matches every BelowMinimumError with errors.Is.
var ErrBelowMinimum = errors.New("the order is below the minimum order value")

// Is lets errors.Is(err, ErrBelowMinimum) succeed.
func (e *BelowMinimumError) Is(target error) bool { return target == ErrBelowMinimum }

// Item is a line of the basket. Prices are in cents.
type Item struct {
	Name       string
	PriceCents int
	Quantity   int
}

// Order is a placed order.
type Order struct {
	ID               string
	Items            []Item
	ItemsCents       int
	TotalCents       int // items plus delivery
	Status           Status
	PaymentMethod    string
	ExpectedDelivery time.Time
	Reserved         bool
}

// PaymentProvider charges and refunds payments. Charge returns ErrDeclined when it declines.
type PaymentProvider interface {
	Charge(method string, cents int) error
	Refund(method string, cents int) error
}

// Shop takes orders in memory.
type Shop struct {
	provider PaymentProvider
	now      func() time.Time
	orders   map[string]*Order
	next     int
}

// NewShop returns a shop that takes payments through p.
func NewShop(p PaymentProvider) *Shop {
	return &Shop{provider: p, now: time.Now, orders: map[string]*Order{}}
}

// Cancel cancels a paid order: it releases the reserved items and refunds the
// amount paid. A dispatched order cannot be cancelled (BR-003).
func (s *Shop) Cancel(id string) (Order, error) {
	o, ok := s.orders[id]
	if !ok {
		return Order{}, ErrUnknownOrder
	}
	if o.Status == StatusDispatched {
		return *o, ErrDispatched
	}
	if o.Status == StatusCancelled {
		return *o, ErrAlreadyCancelled
	}
	if err := s.provider.Refund(o.PaymentMethod, o.TotalCents); err != nil {
		return *o, ErrRefundFailed // the cause stays inside
	}
	o.Reserved = false
	o.Status = StatusCancelled
	return *o, nil
}

// itemsCents adds up the price of the items, refusing an invalid item.
func itemsCents(items []Item) (int, error) {
	sum := 0
	for _, it := range items {
		if it.Name == "" || it.Quantity < 1 || it.PriceCents < 0 ||
			it.Quantity > maxPriceOrQuantity || it.PriceCents > maxPriceOrQuantity {
			return 0, ErrInvalidItem
		}
		sum += it.PriceCents * it.Quantity
		if sum > maxOrderCents {
			return 0, ErrInvalidItem
		}
	}
	return sum, nil
}

// PlaceOrder records a paid order for the items. The payment methods are tried in
// order: when the provider declines one, the next is tried (UC-001, flow 5a). The order is
// recorded, and its items reserved, only after a payment is confirmed.
func (s *Shop) PlaceOrder(items []Item, methods ...string) (Order, error) {
	if len(items) == 0 {
		return Order{}, ErrEmptyBasket
	}
	sum, err := itemsCents(items)
	if err != nil {
		return Order{}, err
	}
	if sum < MinimumOrderCents {
		return Order{}, &BelowMinimumError{MissingCents: MinimumOrderCents - sum}
	}
	if len(methods) == 0 {
		return Order{}, ErrNoPaymentMethod
	}
	for _, m := range methods {
		if m == "" {
			return Order{}, ErrNoPaymentMethod
		}
	}
	total := sum + DeliveryCents
	for _, m := range methods {
		err := s.provider.Charge(m, total)
		if errors.Is(err, ErrDeclined) {
			continue
		}
		if err != nil {
			return Order{}, ErrPaymentFailed // the cause stays inside
		}
		s.next++
		o := &Order{
			ID:               fmt.Sprintf("O-%d", s.next),
			Items:            append([]Item(nil), items...),
			ItemsCents:       sum,
			TotalCents:       total,
			Status:           StatusPaid,
			PaymentMethod:    m,
			ExpectedDelivery: s.now().AddDate(0, 0, DeliveryDays),
			Reserved:         true,
		}
		s.orders[o.ID] = o
		return *o, nil
	}
	return Order{}, ErrAllPaymentMethodsDeclined
}
