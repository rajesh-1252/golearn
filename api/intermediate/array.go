package intermediate

import "fmt"

// An array in Go is a fixed-size collection of elements of the same type. Once you define its size, you cannot change it.

func Array() {
	arr := [5]int{1, 2, 3, 4}
	// change array element
	arr[4] = 7
	// access the element
	fmt.Println(arr[1])
	// loot through array
	for i := 0; i < len(arr); i++ {
		fmt.Println(arr[i])
	}
	// using range
	for index, value := range arr {
		fmt.Println(index, value)
	}
	// multi dimensional array
	multi := [3][2]int{{1, 2}, {2, 4}, {2, 4}}
	fmt.Println(multi)
	fmt.Println(arr)
}
