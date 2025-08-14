// https://chatgpt.com/c/68752d58-87a4-8000-b7a7-6a83d62b1a53
package intermediate

import (
	"encoding/json"
	"fmt"
	"log"
)

type book struct {
	Title  string  `json:"title"`
	Author string  `json:"author"`
	Pages  int     `json:"pages"`
	Price  float64 `json:"price"`
}

type library struct {
	name  string
	books []*book
}

func newBook(name string, author string) *book {
	return &book{
		Title:  name,
		Author: author,
		Pages:  1,
		Price:  2,
	}
}

func (b *book) Summary() string {
	return fmt.Sprintf("Title: %s, Author: %s, Pages: %d, Price: $%.2f", b.Title, b.Author, b.Pages, b.Price)
}

func (l *library) addBook(b *book) {
	l.books = append(l.books, b)
}

func (l *library) totalBooks() int {
	return len(l.books)
}

func (b *book) convertBookToJSON() {
	jsonData, err := json.Marshal(b)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(jsonData))
}

func (b *book) updatePrice(price float64) {
	b.Price = price
}

func (b *book) DisplayTitle() {
	fmt.Println(b.Title)
}

func StructExample() {
	book1 := newBook("hp", "Jk")
	book2 := newBook("rich dad", "robert")
	fmt.Println(book1.Summary())
	libary1 := library{
		name:  "libary1",
		books: []*book{},
	}
	libary1.addBook(book1)
	libary1.addBook(book2)
	book2.convertBookToJSON()
	book2.updatePrice(200)
	fmt.Println("book2 price", book2)

	msg := "abc"
	fmt.Println(msg)
}
