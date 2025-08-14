package intermediate

import "fmt"

type student struct {
	name string
}

// value receiver
// 1. Here, s is a copy of the struct.
// 2.  Any modifications inside this method won’t affect the original student struct.
func (s student) sayName() {
	fmt.Println(s.name)
}

// pointer receiver
// Here, s is a pointer to the original struct, meaning it modifies the original instance.
func (s *student) changeName() {
	s.name = "changed"
}

func Pointer() {
	s := student{name: "rajesh"} // instance of student
	s.sayName()
	s.changeName()
	s.sayName()
}
