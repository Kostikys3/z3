package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// проверка простого числа
func isPrime(n int) bool {
	if n < 2 {
		return false
	}
	for i := 2; i*i <= n; i++ {
		if n%i == 0 {
			return false
		}
	}
	return true
}

func parseRange(s string) (int, int, error) {
	parts := strings.Split(s, ":")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("неправильный формат диапазона: %s", s)
	}
	start, err1 := strconv.Atoi(parts[0])
	end, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("ошибка парсинга чисел")
	}
	if start > end {
		start, end = end, start
	}
	return start, end, nil
}

func main() {
	fileName := flag.String("file", "primes.txt", "имя выходного файла")
	timeout := flag.Int("timeout", 10, "таймаут в секундах")
	ranges := flag.String("range", "", "диапазоны через запятую, пример: 1:10,100:200")

	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
	defer cancel()

	primesChan := make(chan int, 100)
	var wg sync.WaitGroup

	// парсим диапазоны
	rangeList := strings.Split(*ranges, ",")
	for _, r := range rangeList {
		if r == "" {
			continue
		}
		start, end, err := parseRange(r)
		if err != nil {
			fmt.Println("Ошибка:", err)
			continue
		}

		wg.Add(1)
		go func(s, e int) {
			defer wg.Done()
			for i := s; i <= e; i++ {
				select {
				case <-ctx.Done():
					return
				default:
					if isPrime(i) {
						primesChan <- i
					}
				}
			}
		}(start, end)
	}

	// горутина для записи в файл
	go func() {
		f, err := os.Create(*fileName)
		if err != nil {
			fmt.Println("Ошибка создания файла:", err)
			cancel()
			return
		}
		defer f.Close()

		for p := range primesChan {
			_, _ = f.WriteString(fmt.Sprintf("%d\n", p))
		}
	}()

	wg.Wait()
	close(primesChan)

	fmt.Println("Готово! Результаты записаны в", *fileName)
}
