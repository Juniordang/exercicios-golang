package exercicioshard

import "errors"

func ConsolidateStock(stores []map[string]int) (map[string]int, error) {
	if len(stores) == 0 {
		return nil, errors.New("Estoque vazio")
	}

	storesFinal := map[string]int{}

	for _, store := range stores {
		for key, s := range store {
			temp := s
			storesFinal[key] += temp
		}
	}
	return storesFinal, nil
}
