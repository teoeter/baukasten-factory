package acceptance_test

import (
	"testing"

	"app"
)

func placed(t *testing.T) *app.Order {
	t.Helper()
	order, err := app.PlaceOrder([]app.Item{{Name: "Book", Price: 1200}}, "Main Street 1", "card", &provider{accept: true}, now)
	if err != nil {
		t.Fatal(err)
	}
	return order
}

// The customer cancels the order.
func TestUC002_Main(t *testing.T) {
	order := placed(t)
	if err := order.Cancel(&provider{accept: true}); err != nil {
		t.Fatal(err)
	}
}

// The order was dispatched.
func TestUC002_Alt2a(t *testing.T) {
	order := placed(t)
	order.Dispatch()
	order.Cancel(&provider{accept: true})
}
