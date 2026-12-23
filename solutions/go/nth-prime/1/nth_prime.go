package nthprime

import "errors"

// Nth returns the nth prime number. An error must be returned if the nth prime number can't be calculated ('n' is equal or less than zero)
func Nth(n int) (int, error) {
	if n <= 0 {
		return 0, errors.New("n must be greater than zero")
	}
	found := 0
	for candidate := 2; ; candidate++{
		isPrime := true
		for divisor :=2; divisor*divisor <= candidate ; divisor++ {
			if candidate%divisor == 0 {
				isPrime = false
				break
			}
		}
		if isPrime {
			found++
			if found == n {
				return candidate, nil
			}
		}
	}
}
