package interfaceeg

import "fmt"

type Speaker interface {
	Speak()
}

type Dog struct{}

type Cat struct{}

func (d Dog) Speak() string {
	return "Bow"
}

func (c Cat) Speak() string {
	return "meo"
}

func InterfaceEg() {
	d := Dog{}
	dog := d.Speak()
	c := Cat{}
	cat := c.Speak()
	fmt.Println(dog, cat)
}
