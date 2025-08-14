package shortpolling

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

var counter1 = 0

type Response struct {
	Status string `json:"status"`
	Data   string `json:"data"`
	Stop   bool   `json:"stop"`
}

func updateHandler1(w http.ResponseWriter, r *http.Request) {
	counter1++

	if counter1 > 10 {
		resp := Response{Status: "OK", Data: "No more updates", Stop: true}
		json.NewEncoder(w).Encode(resp)
		return
	}

	resp := Response{Status: "OK", Data: fmt.Sprintf("Data update: %d", counter1), Stop: false}
	json.NewEncoder(w).Encode(resp)
}

func startServer1() {
	http.HandleFunc("/poll", updateHandler)
	fmt.Println("Server started at http://localhost:8081")
	if err := http.ListenAndServe(":8081", nil); err != nil {
		fmt.Println("Error starting server:", err)
	}
}

func pollServer1() {
	interval := 2 * time.Second
	maxInterval := 10 * time.Second

	for {
		resp, err := http.Get("http://localhost:8081/poll")
		if err != nil {
			fmt.Println("Error making request:", err)
			return
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Println("Error reading response body:", err)
			return
		}

		var serverResp Response
		if err := json.Unmarshal(body, &serverResp); err != nil {
			fmt.Println("Error parsing JSON:", err)
			return
		}

		fmt.Println("Received from server:", serverResp.Data)

		if serverResp.Stop {
			fmt.Println("Stopping polling as server requested.")
			break
		}

		time.Sleep(interval)
		// Implementing exponential backoff
		if interval < maxInterval {
			interval = interval * 2
		}
	}
}

func main() {
	go startServer()
	time.Sleep(1 * time.Second)
	pollServer()
}
