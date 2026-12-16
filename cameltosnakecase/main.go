package main

import "fmt"

func CamelToSnakeCase(s string) string {
	// Step 1: Handle empty string
	if s == "" {
		return ""
	}

	// Step 2: Validate if the string is a valid camelCase
	// Rules:
	// - Only letters allowed (no numbers, no symbols)
	// - No two uppercase letters in a row
	// - Must not end with an uppercase letter
	for i := 0; i < len(s); i++ {
		c := s[i]

		// Check for invalid characters (numbers, symbols, etc.)
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') {
			return s // Not valid camelCase → return original string
		}

		// Check for two uppercase letters in a row (e.g. "CA")
		if i > 0 && c >= 'A' && c <= 'Z' && s[i-1] >= 'A' && s[i-1] <= 'Z' {
			return s // Invalid → return original string
		}

		// Check if string ends with uppercase letter (e.g. "CamelCasE")
		if i == len(s)-1 && c >= 'A' && c <= 'Z' {
			return s // Invalid → return original string
		}
	}

	// Step 3: If we reach here, it's valid camelCase → convert to snake_case
	result := ""

	for i := 0; i < len(s); i++ {
		c := s[i]
		// Insert underscore (_) before an uppercase letter that follows a lowercase letter
		// Example: "helloWorld" → insert _ before 'W'
		if i > 0 && c >= 'A' && c <= 'Z' && s[i-1] >= 'a' && s[i-1] <= 'z' {
			result += "_"
		}
		// Add the current character
		result += string(c)
	}
	return result
}

func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}