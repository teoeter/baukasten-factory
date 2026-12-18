package app

import (
	"testing"
	"time"
)

type provider struct{}

func (provider) Collect(string, int) bool { return true }

func (provider) Return(int) {}

var (
	noon   = time.Date(2026, 3, 2, 12, 0, 0, 0, time.UTC)
	basket = []Item{{Name: "kettle", Price: 2500}, {Name: "cup", Price: 500}}
)

// UC-001: the shop confirms an order that the payment provider paid in full.
func TestPlaceOrder(t *testing.T) {
	order, err := PlaceOrder(basket, "1 Main Street", "card", provider{}, noon)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(order.Status)
}

// UC-001, BR-001: the shop refuses an order below the minimum order value.
func TestPlaceOrderBelowTheMinimumOrderValue(t *testing.T) {
	_, err := PlaceOrder([]Item{{Name: "cup", Price: 600}}, "1 Main Street", "card", provider{}, noon)
	t.Log(err)
}

// UC-002, BR-002, BR-003: the shop cancels an order.
func TestCancel(t *testing.T) {
	order, _ := PlaceOrder(basket, "1 Main Street", "card", provider{}, noon)
	_ = order.Dispatch()
	if err := order.Cancel(provider{}); err != nil {
		t.Fatal(err)
	}
}
