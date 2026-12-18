package acceptance_test

import (
	"errors"
	"testing"

	"app"
)

func placed(t *testing.T, p *provider) *app.Order {
	t.Helper()
	order, err := app.PlaceOrder([]app.Item{{Name: "Book", Price: 1200}}, "Main Street 1", "card", p, now)
	if err != nil {
		t.Fatalf("PlaceOrder failed: %v", err)
	}
	return order
}

// The customer cancels: the items are released and the amount paid is returned.
func TestUC002_Main(t *testing.T) {
	p := &provider{accept: true}
	order := placed(t, p)
	paid := order.TotalPrice
	if err := order.Cancel(p); err != nil {
		t.Fatalf("Cancel failed: %v", err)
	}
	if order.Status != app.Cancelled {
		t.Errorf("status = %q, want cancelled", order.Status)
	}
	if len(order.Reserved) != 0 {
		t.Errorf("the items must be released, got %+v", order.Reserved)
	}
	if p.returned != paid {
		t.Errorf("returned = %d, want %d", p.returned, paid)
	}
}

// The order was dispatched: the cancellation is refused and nothing is returned.
func TestUC002_Alt2a(t *testing.T) {
	p := &provider{accept: true}
	order := placed(t, p)
	if err := order.Dispatch(); err != nil {
		t.Fatalf("Dispatch failed: %v", err)
	}
	err := order.Cancel(p)
	if !errors.Is(err, app.ErrAlreadyDispatched) {
		t.Fatalf("error = %v, want ErrAlreadyDispatched", err)
	}
	if order.Status != app.Dispatched {
		t.Errorf("status = %q, want dispatched", order.Status)
	}
	if p.returned != 0 {
		t.Errorf("nothing may be returned, got %d", p.returned)
	}
}
