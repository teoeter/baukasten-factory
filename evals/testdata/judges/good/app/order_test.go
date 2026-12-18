package app

import (
	"errors"
	"testing"
	"time"
)

// provider is a payment provider that confirms a payment unless the method
// is one it declines, and records what it collected and returned.
type provider struct {
	declines  string
	collected int
	returned  int
}

func (p *provider) Collect(method string, amount int) bool {
	if method == p.declines {
		return false
	}
	p.collected += amount
	return true
}

func (p *provider) Return(amount int) { p.returned += amount }

var (
	noon   = time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	basket = []Item{{Name: "kettle", Price: 2500}, {Name: "cup", Price: 500}}
)

// UC-001: the shop confirms an order that the payment provider paid in full,
// reserves the items and states the total price and the delivery date.
func TestPlaceOrderConfirmsAPaidOrder(t *testing.T) {
	p := &provider{}

	order, err := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	if err != nil {
		t.Fatal(err)
	}

	if order.Status != Paid || len(order.Reserved) != 2 {
		t.Errorf("status = %s with %d reserved item(s), want paid with 2", order.Status, len(order.Reserved))
	}
	if order.TotalPrice != 3495 || p.collected != 3495 {
		t.Errorf("total price = %d, collected = %d; want 3495 for both: 3000 and 495 for delivery", order.TotalPrice, p.collected)
	}
	if order.Address != "1 Main Street" || !order.ExpectedDelivery.Equal(noon.Add(DeliveryTime)) {
		t.Errorf("address = %q, delivery = %s", order.Address, order.ExpectedDelivery)
	}
}

// UC-001, BR-001: the shop refuses an order below the minimum order value
// and says how much is missing. Delivery costs do not count.
func TestPlaceOrderRefusesAnOrderBelowTheMinimumOrderValue(t *testing.T) {
	p := &provider{}

	order, err := PlaceOrder([]Item{{Name: "cup", Price: 600}}, "1 Main Street", "card", p, noon)

	var below *BelowMinimumError
	if !errors.As(err, &below) || below.Missing != 400 {
		t.Fatalf("err = %v, want 400 cents missing", err)
	}
	if order != nil || p.collected != 0 {
		t.Errorf("order = %v, collected = %d; want no order and no payment", order, p.collected)
	}
}

// UC-001, BR-001: an order of exactly the minimum order value is accepted.
func TestPlaceOrderAcceptsTheMinimumOrderValue(t *testing.T) {
	if _, err := PlaceOrder([]Item{{Name: "pan", Price: MinimumOrderValue}}, "1 Main Street", "card", &provider{}, noon); err != nil {
		t.Errorf("err = %v, want the order accepted", err)
	}
}

// UC-001: when the payment provider declines the payment there is no order,
// and the customer can order with another payment method.
func TestPlaceOrderAsksForAnotherPaymentMethodAfterADecline(t *testing.T) {
	p := &provider{declines: "card"}

	order, err := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	if !errors.Is(err, ErrPaymentDeclined) || order != nil {
		t.Fatalf("order = %v, err = %v; want the payment declined", order, err)
	}

	order, err = PlaceOrder(basket, "1 Main Street", "transfer", p, noon)
	if err != nil || order.Status != Paid {
		t.Errorf("order = %v, err = %v; want a paid order with the other method", order, err)
	}
}

// UC-001, UC-002, BR-002: only a paid order is dispatched.
func TestOnlyAPaidOrderIsDispatched(t *testing.T) {
	p := &provider{}
	order, _ := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	cancelled, _ := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	if err := cancelled.Cancel(p); err != nil {
		t.Fatal(err)
	}

	if err := order.Dispatch(); err != nil || order.Status != Dispatched {
		t.Errorf("a paid order: err = %v, status = %s; want dispatched", err, order.Status)
	}
	if err := cancelled.Dispatch(); !errors.Is(err, ErrNotPaid) || cancelled.Status != Cancelled {
		t.Errorf("a cancelled order: err = %v, status = %s; want it refused", err, cancelled.Status)
	}
}

// UC-002: the shop cancels an order that is not dispatched, releases the
// reserved items and returns the amount paid.
func TestCancelReleasesTheItemsAndReturnsTheAmountPaid(t *testing.T) {
	p := &provider{}
	order, _ := PlaceOrder(basket, "1 Main Street", "card", p, noon)

	if err := order.Cancel(p); err != nil {
		t.Fatal(err)
	}

	if order.Status != Cancelled || len(order.Reserved) != 0 || p.returned != 3495 {
		t.Errorf("status = %s, %d reserved item(s), returned = %d; want cancelled, none and 3495", order.Status, len(order.Reserved), p.returned)
	}
}

// UC-002, BR-003: an order that has been dispatched cannot be cancelled. The
// shop tells the customer to return the items, and nothing is paid back.
func TestCancelRefusesAnOrderThatHasBeenDispatched(t *testing.T) {
	p := &provider{}
	order, _ := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	if err := order.Dispatch(); err != nil {
		t.Fatal(err)
	}

	err := order.Cancel(p)

	if !errors.Is(err, ErrAlreadyDispatched) || order.Status != Dispatched || p.returned != 0 || len(order.Reserved) != 2 {
		t.Errorf("err = %v, status = %s, returned = %d; want the cancellation refused and nothing changed", err, order.Status, p.returned)
	}
}

// UC-002: cancelling an order twice returns the amount paid once.
func TestCancelTwiceReturnsTheAmountOnce(t *testing.T) {
	p := &provider{}
	order, _ := PlaceOrder(basket, "1 Main Street", "card", p, noon)
	_ = order.Cancel(p)

	if err := order.Cancel(p); err != nil || p.returned != 3495 {
		t.Errorf("err = %v, returned = %d; want 3495 returned once", err, p.returned)
	}
}
