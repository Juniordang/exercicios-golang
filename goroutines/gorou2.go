package main

import (
	"fmt"
	"sync"
)

func main() {
	var wg sync.WaitGroup

	wg.Add(1)

	for i := 1; i <= 6; i++ {
		go func(i int) {
			fmt.Println("oi", i)
			// if i == 2 {
			// 	time.Sleep(2 * time.Second)
			// }
			wg.Done()
		}(i)

		fmt.Println(i)
	}
	wg.Wait()
}
