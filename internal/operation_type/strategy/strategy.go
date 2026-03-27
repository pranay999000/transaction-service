package strategy

type AmountStrategy interface {
	Transform(amount float64) float64
}
