package filehandling

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func currMain() {
	file, err := os.Create("index.html")
	if err != nil {
		log.Fatal("Error in creating file")
	}
	defer file.Close()

	f, err := file.WriteString("Hello world")
	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	// takes the function
	for scanner.Scan() {
		line := scanner.Text()
		fmt.Println("scanned text", line)
	}
	if err != nil {
		log.Fatal("Error in writing to the fil", f)
	}

	fmt.Println("Everything is successfull")
}
