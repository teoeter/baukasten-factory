package app

import "testing"

func TestDiscountedTakesFivePercentOff(t *testing.T) {
	if got := Discounted(2000); got != 1900 {
		t.Errorf("Discounted(2000) = %d, want 1900", got)
	}
}
