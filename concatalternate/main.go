package main

import "fmt"

func ConcatAlternate(slice1, slice2 []int) []int {
    if len(slice1) == 0 {
        return slice2
    }
    if len(slice2) == 0 {
        return slice1
    }

    var result []int
    len1 := len(slice1)
    len2 := len(slice2)

    // Determine which slice is larger (or equal -> prefer slice1)
    startWith1 := len1 >= len2

    i, j := 0, 0
    if startWith1 {
        // Start with slice1
        for i < len1 || j < len2 {
            if i < len1 {
                result = append(result, slice1[i])
                i++
            }
            if j < len2 {
                result = append(result, slice2[j])
                j++
            }
        }
    } else {
        // Start with slice2 (when len2 > len1)
        for i < len1 || j < len2 {
            if j < len2 {
                result = append(result, slice2[j])
                j++
            }
            if i < len1 {
                result = append(result, slice1[i])
                i++
            }
        }
    }

    return result
}

func main() {
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6}))
	fmt.Println(ConcatAlternate([]int{2, 4, 6, 8, 10}, []int{1, 3, 5, 7, 9, 11}))
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{4, 5, 6, 7, 8, 9}))
	fmt.Println(ConcatAlternate([]int{1, 2, 3}, []int{}))
}
