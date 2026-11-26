package flagarguments

// CalculateExpressShipping обчислює вартість та термін експрес-доставки.
func CalculateExpressShipping(order *Order) (float64, int) {
	cost := order.Weight*15.0 + 100.0
	days := 1
	return cost, days
}

// CalculateStandardShipping обчислює вартість та термін стандартної доставки.
func CalculateStandardShipping(order *Order) (float64, int) {
	cost := order.Weight * 5.0
	days := 5
	return cost, days
}
