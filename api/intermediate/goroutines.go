package intermediate

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func funcWithoutReturnValue(d time.Duration, wg *sync.WaitGroup) {
	fmt.Println("doing work")
	time.Sleep(d)
	fmt.Println("work fineshed")
	wg.Done()
}

func funcWithReturnValue(d time.Duration, resch chan string) {
	fmt.Println("doing work")
	time.Sleep(d)
	fmt.Println("work is done")
	resch <- fmt.Sprintf("the result of the work -> %d\n", rand.Intn(100))
}

func waitGroup() {
	start := time.Now()
	wg := sync.WaitGroup{}
	wg.Add(2)
	go funcWithoutReturnValue(2*time.Second, &wg)
	go funcWithoutReturnValue(4*time.Second, &wg)
	wg.Wait()
	fmt.Printf("Fineshed at %v seconds\n", time.Since(start))
}

func chann() {
	start := time.Now()
	ch := make(chan string)
	go funcWithReturnValue(2*time.Second, ch)
	go funcWithReturnValue(4*time.Second, ch)
	res1 := <-ch
	fmt.Print(res1)
	res2 := <-ch
	fmt.Print(res2)
	fmt.Printf("Fineshed at %v seconds\n", time.Since(start))
}

func GoRoutine() {
	chann()
}
