package main

import (
	"fmt"
)

func ZipString(s string) string {

	if s == "" {
		return ""
	}

	result := ""
	count := 1

	for i := 0; i < len(s); i++ {

		// Check if next character is the same
		if i+1 < len(s) && s[i] == s[i+1] {
			count++
		} else {

			// Add count and character
			result += fmt.Sprint(count) + string(s[i])

			// Reset count
			count = 1
		}
	}

	return result
}

func main() {
	fmt.Println(ZipString("YouuungFellllas"))
	fmt.Println(ZipString("Thee quuick browwn fox juumps over the laaazy dog"))
	fmt.Println(ZipString("Helloo Therre!"))
}
