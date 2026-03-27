package strategy

type CreditVoucherStrategy struct{}

func (s CreditVoucherStrategy) Transform(amount float64) float64 {
	if amount < 0 {
		return -amount
	}
	return amount
}
