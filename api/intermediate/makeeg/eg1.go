package makeeg

import "fmt"

// make([]T, len, cap)

func makeeg() {
	s := make([]int, 2, 8)
	fmt.Println(s)
}
