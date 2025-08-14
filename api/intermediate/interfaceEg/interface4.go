package interfaceeg

import "fmt"

// Interface Composition
type Reader interface {
	Read() string
}

type Writer interface {
	Write(s string)
}

type ReadWrite interface {
	Reader
	Writer
}

type File struct {
	content string
}

func (f *File) Read() string {
	return f.content
}

func (f *File) Write(s string) {
	f.content = s
}

func Compostion() {
	var rw ReadWrite = &File{}
	rw.Write("hello")
	fmt.Println(rw.Read())
}
