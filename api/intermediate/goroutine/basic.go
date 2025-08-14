// https://chatgpt.com/c/6890e0cd-5110-8326-b5b4-2a1d9597b500
package goroutine

import (
	"fmt"
	"sync"
	"time"
)

func print() {
	for i := 0; i < 3; i++ {
		fmt.Println("inside go routine")
		time.Sleep(time.Millisecond * 500)
	}
}

func worker(id int, wg *sync.WaitGroup) {
	defer wg.Done()
	fmt.Println("worker stared", id)
	time.Sleep(time.Second)
	fmt.Println("work is done", id)
}

func Channel() {
	ch := make(chan int, 4)

	ch <- 3
	ch <- 4
	go func() {
		ch <- 1
	}()

	go func() {
		ch <- 2
	}()

	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)
}

func unBufferedChan() {
	ch := make(chan int)
	go func() {
		ch <- 1
	}()

	fmt.Println("sending")
}

func sharingMessages() {
	ping := make(chan string)
	pong := make(chan string)

	go func() {
		fmt.Println("sending ping")
		ping <- "ping"
	}()

	go func() {
		fmt.Println("recieving ping")
		ping := <-ping
		pong <- ping
	}()
	fmt.Println("final message", <-pong)
}

func channelRange() {
	ch := make(chan int)

	go func() {
		for i := 0; i <= 5; i++ {
			ch <- i
		}
		close(ch)
	}()

	// for v := range ch {
	// 	fmt.Println(v)
	// }
}

func selectStatement() {
	chan1 := make(chan string)
	chan2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		chan1 <- "hello"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		chan2 <- "world"
	}()

	select {
	case msg1 := <-chan1:
		fmt.Println(msg1)
	case msg2 := <-chan2:
		fmt.Println(msg2)
	}
}

func Basic() {
	// go print()
	// fmt.Println("from main")
	// time.Sleep(time.Second * 2)
	//
	// var wg sync.WaitGroup
	// wg.Add(3)
	// for i := range 3 {
	// 	go worker(i, &wg)
	// }
	// wg.Wait()
	selectStatement()
}
