// https://chatgpt.com/c/67b8bc3a-8160-8000-973b-63f28ce88d6e
package memory

import (
	"fmt"
	"os"
	"reflect"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
)

// Struct to simulate memory allocation
type Data struct {
	a int
	b int
	c int
}

// Function that forces stack allocation
func stackAllocation() Data {
	d := Data{a: 1, b: 2, c: 3} // Allocated on stack
	return d
}

// Function that forces heap allocation (escaping variable)
func heapAllocation() *Data {
	dsf := &Data{a: 10, b: 20, c: 30} // Allocated on heap
	fa := &Data{a: 10, b: 20, c: 30}  // Allocated on heap
	ifa := &Data{a: 10, b: 20, c: 30} // Allocated on heap
	fmt.Println(dsf, fa, ifa)
	d := &Data{a: 10, b: 20, c: 30} // Allocated on heap
	return d
}

func memory() {
	// Disable GC temporarily to see raw allocations
	debug.SetGCPercent(-1)

	// Stack allocation example
	stackVar := stackAllocation()
	fmt.Println("Stack allocated:", stackVar)

	// Heap allocation example
	heapVar := heapAllocation()
	fmt.Println("Heap allocated:", heapVar)

	// Force GC and print memory stats
	runtime.GC()
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)
	fmt.Printf("\nHeap Alloc: %d KB\n", memStats.HeapAlloc/1024)
	fmt.Printf("Heap Objects: %d\n", memStats.HeapObjects)

	// Write memory profile
	f, _ := os.Create("mem.prof")
	pprof.WriteHeapProfile(f)
	f.Close()

	fmt.Println("Memory profile saved to mem.prof. Use 'go tool pprof mem.prof' to analyze.")
}

func emptyObject() {
	var memStatsStruct runtime.MemStats
	runtime.ReadMemStats(&memStatsStruct)
	numFields := reflect.TypeOf(memStatsStruct)
	fmt.Println(numFields)
	fmt.Printf("\nHeap Alloc: %d KB\n", memStatsStruct.HeapAlloc/1024)
	fmt.Printf("Heap Objects: %d\n", memStatsStruct.HeapObjects)
}

func Memory() {
	// memory()
	emptyObject()
}
