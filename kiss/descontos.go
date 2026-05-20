package kiss

func CalcDescontos(precoProduto float64) int64 {
	if precoProduto > 1000 {
		return 10
	}
	if precoProduto > 500 {
		return 5
	}
	return 0
}
