package shortpolling

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

var counter = 0

func updateHandler(w http.ResponseWriter, r *http.Request) {
	counter1++
	if counter1 == 10 {
		fmt.Fprintf(w, "STOP")
		return
	}
	fmt.Fprintf(w, "Data update: %d", counter1)
}

func startServer() {
	http.HandleFunc("/poll", updateHandler)
	fmt.Println("Server started at http://localhost:8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func pollServer() {
	for {
		resp, err := http.Get("http://localhost:8081/poll")
		if err != nil {
			fmt.Println("Error making request:", err)
			return
		}
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("error while reading")
		}
		if string(body) == "STOP" {
			fmt.Println("received data from the server polling stopped", string(body))
			break
		}
		fmt.Println("Received from server:", string(body))
		time.Sleep(1 * time.Second)
	}
}

func ShortPolling() {
	// Run the server in a goroutine (background task)
	go startServer()
	// Give the server some time to start before client begins polling
	time.Sleep(1 * time.Second)
	// Start polling the server in the main function
	pollServer()
}
