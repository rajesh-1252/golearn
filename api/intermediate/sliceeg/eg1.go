// https://chatgpt.com/c/688718a4-4b84-8000-8e38-3a7620065744
package sliceeg

import "fmt"

func arr() {
	var arr [3]int
	arr[0] = 0
	arr[1] = 1
	arr[2] = 2
	fmt.Println(arr)
	arr2 := [3]int{1, 2, 3}
	fmt.Println(arr2)
}

func sliceeg() {
	sli := []int{1, 2, 3}
	sli = append(sli, 4, 5, 6)
	fmt.Println(sli)
	fmt.Println(len(sli))
	fmt.Println(cap(sli))
}

func SliceEg() {
}
