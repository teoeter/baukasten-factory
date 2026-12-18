package app

// LoyaltyDiscount is the share of the order value, in percent, that a
// returning customer gets off.
const LoyaltyDiscount = 5

// Discounted returns value less the loyalty discount, in euro cents.
func Discounted(value int) int {
	return value - value*LoyaltyDiscount/100
}
