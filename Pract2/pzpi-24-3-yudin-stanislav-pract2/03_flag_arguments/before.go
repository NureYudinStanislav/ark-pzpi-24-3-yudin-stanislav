package flagarguments

type Order struct {
	Weight float64
}

// CalculateShipping приймає булевий прапорець isExpress, через що поєднує дві різні
// стратегії розрахунку вартості та термінів доставки в одному тілі.
func CalculateShipping(order *Order, isExpress bool) (float64, int) {
	if isExpress {
		cost := order.Weight*15.0 + 100.0
		days := 1
		return cost, days
	}
	cost := order.Weight * 5.0
	days := 5
	return cost, days
}
