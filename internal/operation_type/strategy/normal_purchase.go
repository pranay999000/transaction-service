package strategy

type NormalPurchaseStrategy struct{}

func (s NormalPurchaseStrategy) Transform(amount float64) float64 {
	if amount > 0 {
		return -amount
	}
	return amount
}
