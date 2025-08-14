package mapeg

import "fmt"

type User struct {
	name string
	age  int
}

type Point struct {
	x, y int
}

func MapEg1() {
	user := map[string]string{
		"name": "rajesh",
	}
	rank := map[int]User{}
	boolean := map[bool]User{}
	point := map[Point]User{}
	withFunction := map[string]func() string{
		"hello": func() string {
			return "hello"
		},
		"world": func() string {
			return "world"
		},
	}
	point1 := Point{
		x: 1,
		y: 2,
	}
	fmt.Println(user, rank, boolean, point[point1], withFunction)
}
