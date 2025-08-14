package perf

import "fmt"

func ThirtyTwoBitPerf() {
	var slices [][]byte
	i := 0

	for {
		// Allocate 100 MB chunks
		chunk := make([]byte, 100*1024*1024)
		slices = append(slices, chunk)
		i++
		fmt.Printf("Allocated %d00 MB\n", i)

		// Prevent optimization
		slices[len(slices)-1][0] = byte(i)
	}
}
