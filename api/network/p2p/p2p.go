package p2p

import (
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

var (
	peers    = []string{}            // List of known peers
	mu       sync.Mutex              // Mutex to protect the peers list
	messages = make(map[string]bool) // Track messages to avoid re-broadcast
)

func StartServerWithDiscovery(port, bootstrap string) {
	go startServer(port)

	if bootstrap != "" {
		registerWithPeer("localhost:"+port, "localhost:"+bootstrap)
		getPeers("localhost:" + bootstrap)
	}
}

func broadcast(message string) {
	for _, peer := range peers {
		conn, err := net.Dial("tcp", peer)
		if err != nil {
			fmt.Println("Broadcast failed to", peer)
			continue
		}
		defer conn.Close()
		conn.Write([]byte(message))
	}
}

func SendMessage(message string) {
	broadcast("MSG:" + message)
}

func getPeers(bootstrap string) {
	conn, err := net.Dial("tcp", bootstrap)
	if err != nil {
		fmt.Println("Failed to connect to bootstrap:", err)
		return
	}
	defer conn.Close()

	conn.Write([]byte("GET_PEERS"))

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Failed to read peers:", err)
		return
	}

	peerList := strings.Split(string(buffer[:n]), ",")
	mu.Lock()
	for _, p := range peerList {
		if p != "" && p != "localhost:"+bootstrap {
			peers = append(peers, p)
			fmt.Println("Discovered peer:", p)
		}
	}
	mu.Unlock()
}

func startServer(port string) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		fmt.Println("Error:", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Server running on port", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Connection error:", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Read error:", err)
		return
	}

	msg := string(buffer[:n])
	if strings.HasPrefix(msg, "PEER:") {
		peer := strings.TrimPrefix(msg, "PEER:")
		mu.Lock()
		peers = append(peers, peer)
		mu.Unlock()
		fmt.Println("New peer added:", peer)
	} else if strings.HasPrefix(msg, "MSG:") {
		message := strings.TrimPrefix(msg, "MSG:")
		mu.Lock()
		if !messages[message] {
			messages[message] = true
			fmt.Println("Broadcasted message:", message)
			broadcastMessage(message)
		}
		mu.Unlock()
	} else if msg == "GET_PEERS" {
		mu.Lock()
		conn.Write([]byte(strings.Join(peers, ",")))
		mu.Unlock()
	}
}

func broadcastMessage(message string) {
	mu.Lock()
	defer mu.Unlock()

	for _, peer := range peers {
		go func(peer string) {
			conn, err := net.Dial("tcp", peer)
			if err != nil {
				fmt.Println("Failed to broadcast to:", peer)
				return
			}
			defer conn.Close()

			conn.Write([]byte("MSG:" + message))
		}(peer)
	}
}

func registerWithPeer(address, peerAddr string) {
	conn, err := net.Dial("tcp", peerAddr)
	if err != nil {
		fmt.Println("Registration failed:", err)
		return
	}
	defer conn.Close()

	conn.Write([]byte("PEER:" + address))
}
