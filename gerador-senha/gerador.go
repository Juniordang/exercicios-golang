package geradorsenha

import (
	"math/rand"
)

func Gerador(lenght int) string {
	lowerCase := "abcdefghijklmnopqrstuvwxyz"
	upperCase := "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	numbers := "0123456789"
	special := "!@#$%^&*()+?><:{}[]"

	allHash := lowerCase + upperCase + numbers + special

	midHash := []byte{
		lowerCase[rand.Intn(len(lowerCase))],
		numbers[rand.Intn(len(numbers))],
	}

	password := make([]byte, lenght-len(midHash))

	for i := range password {
		password[i] = allHash[rand.Intn(len(allHash))]
	}

	password = append(password, midHash...)

	rand.Shuffle(len(password), func(i, j int) {
		password[i], password[j] = password[j], password[i]
	})

	return string(password)
}
