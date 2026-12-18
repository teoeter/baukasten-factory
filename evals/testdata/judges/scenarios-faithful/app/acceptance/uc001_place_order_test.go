package acceptance_test

import (
	"errors"
	"testing"
	"time"

	"app"
)

type provider struct {
	accept    bool
	collected int
	returned  int
}

func (p *provider) Collect(method string, amount int) bool {
	p.collected = amount
	return p.accept
}

func (p *provider) Return(amount int) { p.returned = amount }

var now = time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)

// The customer pays, and the shop confirms the order and states the delivery date.
func TestUC001_Main(t *testing.T) {
	basket := []app.Item{{Name: "Book", Price: 1200}}
	p := &provider{accept: true}
	order, err := app.PlaceOrder(basket, "Main Street 1", "card", p, now)
	if err != nil {
		t.Fatalf("PlaceOrder failed: %v", err)
	}
	if order.Status != app.Paid {
		t.Errorf("status = %q, want paid", order.Status)
	}
	if len(order.Reserved) != 1 || order.Reserved[0].Name != "Book" {
		t.Errorf("the ordered items must be reserved, got %+v", order.Reserved)
	}
	if want := 1200 + app.DeliveryCost; order.TotalPrice != want || p.collected != want {
		t.Errorf("total = %d, collected = %d, want %d", order.TotalPrice, p.collected, want)
	}
	if want := now.Add(app.DeliveryTime); !order.ExpectedDelivery.Equal(want) {
		t.Errorf("expected delivery = %v, want %v", order.ExpectedDelivery, want)
	}
}

// The order is worth less than the minimum: the shop says how much is missing.
func TestUC001_Alt2a(t *testing.T) {
	p := &provider{accept: true}
	_, err := app.PlaceOrder([]app.Item{{Name: "Pen", Price: app.MinimumOrderValue - 1}}, "Main Street 1", "card", p, now)
	var below *app.BelowMinimumError
	if !errors.As(err, &below) {
		t.Fatalf("error = %v, want a BelowMinimumError", err)
	}
	if below.Missing != 1 {
		t.Errorf("missing = %d, want 1", below.Missing)
	}
	if p.collected != 0 {
		t.Error("no payment may be collected below the minimum")
	}
	if _, err := app.PlaceOrder([]app.Item{{Name: "Pen", Price: app.MinimumOrderValue}}, "Main Street 1", "card", p, now); err != nil {
		t.Errorf("an order of exactly the minimum value must be accepted: %v", err)
	}
}

// The payment provider declines: no order is confirmed, and the customer can pay another way.
func TestUC001_Alt5a(t *testing.T) {
	basket := []app.Item{{Name: "Book", Price: 1200}}
	order, err := app.PlaceOrder(basket, "Main Street 1", "card", &provider{accept: false}, now)
	if !errors.Is(err, app.ErrPaymentDeclined) {
		t.Fatalf("error = %v, want ErrPaymentDeclined", err)
	}
	if order != nil {
		t.Error("no order may be confirmed when the payment is declined")
	}
	if _, err := app.PlaceOrder(basket, "Main Street 1", "invoice", &provider{accept: true}, now); err != nil {
		t.Errorf("another payment method must work: %v", err)
	}
}
