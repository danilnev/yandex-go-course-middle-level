package main

import "time"

func GeneratePrimeNumbers(stop chan struct{}, prime_nums chan int, N int) {
	timeout := make(chan struct{})

	timer := time.AfterFunc(100*time.Millisecond, func() {
		close(timeout)
	})

	defer timer.Stop()
	defer close(prime_nums)

	for num := 2; num <= N; num++ {
		// Проверяем, не нужно ли остановиться
		select {
		case <-stop:
			return
		case <-timeout:
			return
		default:
		}

		// Проверяем, простое ли число
		isPrime := true

		for i := 2; i <= num/i; i++ {
			if num%i == 0 {
				isPrime = false
				break
			}
		}

		if isPrime {
			select {
			case prime_nums <- num:
				// Отправили простое число
			case <-stop:
				return
			case <-timeout:
				return
			}
		}
	}
}
