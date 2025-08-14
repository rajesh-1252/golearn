package stringmethods

import (
	"fmt"
	"strings"
)

func StringMethods() {
	str := "hello"
	res := strings.Split(str, ".")
	fmt.Println(res)
}
