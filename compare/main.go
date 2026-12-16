package main

import "fmt"

// Compare compares two strings lexicographically.
// Returns:
//
//	 0  if a == b
//	-1  if a < b
//	 1  if a > b
func Compare(a, b string) int {
	// Get the minimum length of both strings
	minLen := len(a)
	if len(b) < minLen {
		minLen = len(b)
	}

	// Compare character by character
	for i := 0; i < minLen; i++ {
		if a[i] < b[i] {
			return -1
		}
		if a[i] > b[i] {
			return 1
		}
	}

	// If we reach here, the strings are equal up to the shortest length
	if len(a) < len(b) {
		return -1
	}
	if len(a) > len(b) {
		return 1
	}

	return 0
}

func main() {
	fmt.Println(Compare("Hello!", "Hello!"))
	fmt.Println(Compare("Salut!", "lut!"))
	fmt.Println(Compare("Ola!", "Ol"))
}
