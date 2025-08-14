package basic

import "fmt"

func ByteEg() {
	var x byte = 1
	fmt.Println(x)
	var arr []byte = []byte{90, 91, 92}
	textarr := []byte("thhis is a sting")
	fmt.Println(string(arr), textarr)
	var arr1 []byte = []byte{'h', 'w'}
	fmt.Println(string(arr1))
}
