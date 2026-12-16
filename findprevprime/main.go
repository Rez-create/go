package main

import "fmt"

func FindPrevPrime(nb int) int {
	// Keep checking numbers until nb becomes smaller than 2
	for nb >= 2 {
		prime := true
		// Check if nb is divisible by any number before it
		for i := 2; i < nb; i++ {
			if nb%i == 0 {
				prime = false
			}
		}
		// If prime is still true, we found a prime number
		if prime {
			return nb
		}
		// Try the previous number
		nb--
	}
	// No prime found
	return 0
}

func main() {
	fmt.Println(FindPrevPrime(5))
	fmt.Println(FindPrevPrime(4))
}