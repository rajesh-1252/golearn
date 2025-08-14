package threads

import (
	"fmt"
	"runtime"
	"time"
)

func worker(id int, start time.Time) {
	time.Sleep(time.Second) // Simulating work
}

func Threads() {
	start := time.Now()

	for i := 0; i < 1_000_000; i++ {
		go worker(i, start)
	}

	time.Sleep(3 * time.Second) // Wait a bit longer
	fmt.Println("Active Goroutines:", runtime.NumGoroutine())
	fmt.Println("Total Execution Time:", time.Since(start))
}
