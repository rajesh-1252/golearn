// https://chatgpt.com/c/687de856-b188-8000-8c05-437caaecf141
// "You can put anything in me, but before using it, you must tell me exactly what it is."
package interfaceeg

import "fmt"

var any interface{}

func AnyInGo() {
	anyType := any.(string)
	fmt.Println(len(anyType))
}

// let value: any;
// value = 10;
// value = "hello";
// value = true;

// var value interface{}
// value = 10
// value = "hello"
// value = true

// var value interface{} = "hello"
//
// // ❌ fmt.Println(value.length) -- This will NOT compile
//
// // ✅ Type assertion:
// str := value.(string)
// fmt.Println(len(str)) // OK
