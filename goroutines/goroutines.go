package main

// import (
// 	"fmt"
// 	"net/http"
// 	"sync"
// 	"time"
// )

// func main() {
// 	urls := []string{
// 		"https://www.google.com",
// 		"https://www.github.com",
// 		"https://www.youtube.com",
// 		"https://www.cursor.com",
// 		"https://www.microsoft.com",
// 		"https://www.chatgpt.com",
// 		"https://www.linkedin.com",
// 	}

// 	init := time.Now()

// 	fmt.Printf("Iniciando verificações..\n")

// 	var wg sync.WaitGroup
// 	wg.Add(len(urls))

// 	for _, url := range urls {
// 		go verifyServicesStatus(url, &wg)
// 	}

// 	wg.Wait()
// 	fmt.Printf("Finalizado em (%.2fs)\n", time.Since(init).Seconds())
// }

// func verifyServicesStatus(url string, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	start := time.Now()

// 	res, err := http.Get(url)
// 	elapsed := time.Since(start).Seconds()

// 	if err != nil {
// 		fmt.Printf("[ERRO] -%s Está froa do ar ou é inválido! (%.2fs)\n", url, elapsed)
// 		return
// 	}
// 	fmt.Printf("[OK] %s - Status: %d - Tempo: (%.2fs)\n", url, res.StatusCode, elapsed)
// }
