package main

import (
	"fmt"
)

// func main() {

// 	var z [10000000]int
// 	// fmt.Println(z)
// 	teste(z)

// 	var tete = 100
// 	teste2(&tete)

// 	fmt.Println(tete)
// }

// sempre que passa um variável pra uma função, ela recebe uma cópia
func teste(z [10000000]int) {
	// nesse caso vou está copiando esse array pra função, então vou ter essa variável ocupando a
	// memória da main e da função.
	// nesse caso o ponteiro é uma boa
}

func teste2(zz *int) {
	// fica muito mais leve e posso modificar a variável que está la fora.
	*zz = 90
	fmt.Println(*zz)
}
