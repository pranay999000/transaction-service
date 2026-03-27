package strategy

type WithdrawalStrategy struct{}

func (s WithdrawalStrategy) Transform(amount float64) float64 {
	if amount > 0 {
		return -amount
	}
	return amount
}
