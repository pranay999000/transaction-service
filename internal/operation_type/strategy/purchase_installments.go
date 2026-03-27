package strategy

type PurchaseInstallmentsStrategy struct{}

func (s PurchaseInstallmentsStrategy) Transform(amount float64) float64 {
	if amount > 0 {
		return -amount
	}
	return amount
}
