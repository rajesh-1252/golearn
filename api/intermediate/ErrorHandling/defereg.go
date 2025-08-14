package errorhandling

import "fmt"

func defEg() {
	fmt.Println("hello")
	defer fmt.Println("this will run at last")
	fmt.Println("hello2")
}

func DeferEg() {
	defEg()
}
