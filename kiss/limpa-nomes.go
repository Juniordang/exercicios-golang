package kiss

import (
	"strings"
)

func CleanNames(arrNomes []string) []string {
	var cleaned []string

	for _, nome := range arrNomes {
		nomeLimpo := strings.TrimSpace(nome)

		if nomeLimpo == "" {
			continue
		}
		cleaned = append(cleaned, nomeLimpo)
	}
	return cleaned
}
