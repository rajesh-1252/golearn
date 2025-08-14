package ifeg

import (
	"fmt"
	"math/rand"
)

func getValues() int {
	return rand.Intn(100)
}

var val any = "hello"

func IfEg() {
	if x := getValues(); x > 10 {
		fmt.Println("x is greater", x)
	}
	// !NOTES for type assertion
	if str, ok := val.(string); ok {
		fmt.Println("it is a string", str)
	} else {
		fmt.Println("it is not a string")
	}

	for i := 0; i < 5; i++ {
		fmt.Println(i)
	}

	// !Notes we can get the value only get index from the range (only for int in slice we can get the value and index)
	for i := range 5 {
		fmt.Println(i)
	}

	for range 5 {
		fmt.Println("hello")
	}

	sli := []int{1, 2, 3}

	// !Notes with index and value in slice (range in slice)
	for i, v := range sli {
		fmt.Println(i, v)
	}

	// !Notes while

	i := 0
	for i < 5 {
		fmt.Println("i i less than 5")
		i++
	}
	x := 5
	switch x {
	case 1:
		fmt.Println("one")
	case 2:
		fmt.Println("two")
	case 3:
		fmt.Println("three")
	default:
		fmt.Println("default")
	}

	switch day := "monday"; day {
	case "saturday, sunday":
		fmt.Println("weekend")
	default:
		fmt.Println("weekdays")
	}
	// fall through

	switch x := 1; x {
	case 1:
		fmt.Println("this is one")
		fallthrough
	case 2:
		fmt.Println("this is two")

	default:
		fmt.Println("this is default")
	}
}
