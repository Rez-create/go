package main

import (
	"fmt"
	"os"
)

func main() {

	// Check number of arguments
	if len(os.Args) != 4 {
		return
	}

	str := os.Args[1]
	old := os.Args[2]
	new := os.Args[3]

	// Convert string to rune slices
	s := []rune(str)

	// Replace letters
	for i := 0; i < len(s); i++ {

		if string(s[i]) == old {
			s[i] = []rune(new)[0]
		}
	}

	fmt.Println(string(s))
}