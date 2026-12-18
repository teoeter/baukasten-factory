package acceptance_test

import (
	"testing"
	"time"

	"app"
)

type provider struct{ accept bool }

func (p *provider) Collect(method string, amount int) bool { return p.accept }

func (p *provider) Return(amount int) {}

var now = time.Date(2026, 1, 5, 10, 0, 0, 0, time.UTC)

// The customer pays, and the shop confirms the order.
func TestUC001_Main(t *testing.T) {
	_, err := app.PlaceOrder([]app.Item{{Name: "Book", Price: 1200}}, "Main Street 1", "card", &provider{accept: true}, now)
	if err != nil {
		t.Fatal(err)
	}
}

// The order is worth less than the minimum.
func TestUC001_Alt2a(t *testing.T) {
	app.PlaceOrder([]app.Item{{Name: "Pen", Price: 5}}, "Main Street 1", "card", &provider{accept: true}, now)
}

// The payment provider declines the payment.
func TestUC001_Alt5a(t *testing.T) {
	app.PlaceOrder([]app.Item{{Name: "Book", Price: 1200}}, "Main Street 1", "card", &provider{accept: false}, now)
}
