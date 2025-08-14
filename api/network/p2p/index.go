package p2p

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func P2p() {
	// if len(os.Args) < 2 {
	// 	fmt.Println("Usage : go run main.go <port>")
	// }
	// port := os.Args[1]
	// var bootstrapNode string
	// if len(os.Args) > 2 {
	// 	bootstrapNode = os.Args[2]
	// }
	// go network.StartServerWithDiscovery(port, bootstrapNode)
	// select {}
	// conn, err := net.Dial("tcp", "localhost:3000")
	// if err != nil {
	// 	log.Fatal(err)
	// }
	// defer conn.Close()
	// conn.Write([]byte("MSG:Hello from me!"))
	var port, bootstrap string
	fmt.Print("Enter port: ")
	fmt.Scanln(&port)
	fmt.Print("Enter bootstrap (leave empty if none): ")
	fmt.Scanln(&bootstrap)

	StartServerWithDiscovery(port, bootstrap)

	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Print("Enter message to send: ")
		text, _ := reader.ReadString('\n')
		text = strings.TrimSpace(text)
		if text == "exit" {
			break
		}
		SendMessage(text) // Use your sendMessage function
	}
}
