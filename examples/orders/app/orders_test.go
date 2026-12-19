package app

import (
	"errors"
	"testing"
	"time"
)

type fakeProvider struct {
	declined  map[string]bool
	charges   []string
	refunds   []int
	refundErr error
}

func (f *fakeProvider) Charge(method string, cents int) error {
	f.charges = append(f.charges, method)
	if f.declined[method] {
		return ErrDeclined
	}
	return nil
}

func (f *fakeProvider) Refund(method string, cents int) error {
	f.refunds = append(f.refunds, cents)
	return f.refundErr
}

func newTestShop(p PaymentProvider) *Shop {
	s := NewShop(p)
	s.now = func() time.Time { return time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC) }
	return s
}

// UC-001: a basket worth the minimum gives a paid order with reserved items, a total with delivery and an expected delivery date.
func TestPlaceOrderMainFlow(t *testing.T) {
	s := newTestShop(&fakeProvider{})
	o, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 500, Quantity: 2}}, "card")
	if err != nil {
		t.Fatal(err)
	}
	if o.Status != StatusPaid || !o.Reserved {
		t.Errorf("status %q reserved %v", o.Status, o.Reserved)
	}
	if o.TotalCents != 1000+DeliveryCents {
		t.Errorf("total %d", o.TotalCents)
	}
	if want := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC); !o.ExpectedDelivery.Equal(want) {
		t.Errorf("delivery %v", o.ExpectedDelivery)
	}
}

// UC-001: BR-001 refuses an order below 10 euros and says how much is missing; no order and no charge.
func TestPlaceOrderBelowMinimum(t *testing.T) {
	p := &fakeProvider{}
	s := newTestShop(p)
	_, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 999, Quantity: 1}}, "card")
	var bm *BelowMinimumError
	if !errors.Is(err, ErrBelowMinimum) || !errors.As(err, &bm) || bm.MissingCents != 1 {
		t.Fatalf("err %v", err)
	}
	if len(p.charges) != 0 || len(s.orders) != 0 {
		t.Error("nothing may be charged or recorded")
	}
}

// UC-001 flow 5a: a declined payment moves on to another method; the order is recorded only once payment is confirmed.
func TestPlaceOrderDeclinedThenRetry(t *testing.T) {
	p := &fakeProvider{declined: map[string]bool{"card": true}}
	s := newTestShop(p)
	o, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card", "paypal")
	if err != nil {
		t.Fatal(err)
	}
	if o.PaymentMethod != "paypal" || len(p.charges) != 2 {
		t.Errorf("method %q charges %v", o.PaymentMethod, p.charges)
	}
}

// UC-001 flow 5a: when every method is declined no order is recorded.
func TestPlaceOrderAllDeclined(t *testing.T) {
	p := &fakeProvider{declined: map[string]bool{"card": true}}
	s := newTestShop(p)
	_, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card")
	if !errors.Is(err, ErrAllPaymentMethodsDeclined) || len(s.orders) != 0 {
		t.Fatalf("err %v orders %d", err, len(s.orders))
	}
}

// UC-001: the precondition that the basket holds valid items and a payment method is named.
func TestPlaceOrderInvalidInput(t *testing.T) {
	s := newTestShop(&fakeProvider{})
	if _, err := s.PlaceOrder(nil, "card"); !errors.Is(err, ErrEmptyBasket) {
		t.Errorf("empty: %v", err)
	}
	if _, err := s.PlaceOrder([]Item{{Name: "", PriceCents: 1000, Quantity: 1}}, "card"); !errors.Is(err, ErrInvalidItem) {
		t.Errorf("invalid: %v", err)
	}
	for _, it := range []Item{
		{Name: "pen", PriceCents: 1000, Quantity: 0},
		{Name: "pen", PriceCents: -1, Quantity: 1},
		{Name: "pen", PriceCents: 4, Quantity: 1 << 62},
	} {
		if _, err := s.PlaceOrder([]Item{it}, "card"); !errors.Is(err, ErrInvalidItem) {
			t.Errorf("item %+v: %v", it, err)
		}
	}
	if _, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}); !errors.Is(err, ErrNoPaymentMethod) {
		t.Errorf("no method: %v", err)
	}
}

// UC-002: cancelling a paid order releases the items, refunds the amount paid and records the order as cancelled.
func TestCancelMainFlow(t *testing.T) {
	p := &fakeProvider{}
	s := newTestShop(p)
	o, err := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card")
	if err != nil {
		t.Fatal(err)
	}
	c, err := s.Cancel(o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if c.Status != StatusCancelled || c.Reserved {
		t.Errorf("status %q reserved %v", c.Status, c.Reserved)
	}
	if len(p.refunds) != 1 || p.refunds[0] != o.TotalCents {
		t.Errorf("refunds %v", p.refunds)
	}
}

// UC-002: BR-003 refuses to cancel a dispatched order; nothing is refunded and the order stays dispatched.
func TestCancelDispatched(t *testing.T) {
	p := &fakeProvider{}
	s := newTestShop(p)
	o, _ := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card")
	s.orders[o.ID].Status = StatusDispatched
	if _, err := s.Cancel(o.ID); !errors.Is(err, ErrDispatched) {
		t.Fatalf("err %v", err)
	}
	if len(p.refunds) != 0 || s.orders[o.ID].Status != StatusDispatched {
		t.Error("nothing may be refunded or changed")
	}
}

// UC-002: an order that was cancelled cannot be cancelled again and is not refunded twice.
func TestCancelTwice(t *testing.T) {
	p := &fakeProvider{}
	s := newTestShop(p)
	o, _ := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card")
	if _, err := s.Cancel(o.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Cancel(o.ID); !errors.Is(err, ErrAlreadyCancelled) || len(p.refunds) != 1 {
		t.Fatalf("err %v refunds %v", err, p.refunds)
	}
}

// UC-002: an order that does not exist cannot be cancelled.
func TestCancelUnknown(t *testing.T) {
	s := newTestShop(&fakeProvider{})
	if _, err := s.Cancel("O-9"); !errors.Is(err, ErrUnknownOrder) {
		t.Fatalf("err %v", err)
	}
}

// UC-002: when the refund fails the order stays paid and keeps its reservation.
func TestCancelRefundFails(t *testing.T) {
	p := &fakeProvider{}
	s := newTestShop(p)
	o, _ := s.PlaceOrder([]Item{{Name: "pen", PriceCents: 1000, Quantity: 1}}, "card")
	p.refundErr = errors.New("down")
	if _, err := s.Cancel(o.ID); !errors.Is(err, ErrRefundFailed) {
		t.Fatalf("err %v", err)
	}
	if s.orders[o.ID].Status != StatusPaid || !s.orders[o.ID].Reserved {
		t.Error("order must stay paid")
	}
}
