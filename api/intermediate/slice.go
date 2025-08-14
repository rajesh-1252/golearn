package intermediate

import (
	"fmt"
	"slices"
)

// A slice is a dynamically-sized, flexible view of an underlying array. Unlike arrays, slices are passed by reference (not copied), making them more efficient.

func Slice() {
	s := []int{6, 5, 4, 3, 2, 1}

	// sliceing array

	// appending element
	slices.Sort(s)

	fmt.Println(s)
	// make(type, length, capacity) // For slices
	// make(type, size)             // For maps & channels

	arr := make([]int, 10)
	slice := make([]int, 1, 11)
	fmt.Println(arr, slice, len(slice))
}
