// https://chatgpt.com/c/689a167c-ab4c-8329-a290-ed10782d78aa

package terminal

import (
	"bufio"
	"fmt"
	"os"

	"golang.org/x/term"
)

func first() {
	reader := bufio.NewReader(os.Stdin)
	// scanner := bufio.NewScanner(os.Stdin)
	fmt.Println("Enter you name")
	name, _ := reader.ReadString('\n')
	fmt.Printf("the name is %s", name)
}

func second() {
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		panic(err)
	}

	defer term.Restore(int(os.Stdin.Fd()), oldState)

	fmt.Println(oldState)
	var b []byte = make([]byte, 1)

	os.Stdin.Read(b)

	fmt.Printf("you pressed %q\n", b)
}

func Basic() {
	second()
}
