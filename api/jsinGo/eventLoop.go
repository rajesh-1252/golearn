package jsingo

import (
	"container/heap"
	"fmt"
	"sync"
	"time"
)

// Timer struct for Timer Queue
type Timer struct {
	expiration time.Time
	task       func()
	index      int
}

type TimerHeap []*Timer

func (h TimerHeap) Len() int           { return len(h) }
func (h TimerHeap) Less(i, j int) bool { return h[i].expiration.Before(h[j].expiration) }
func (h TimerHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].index = i
	h[j].index = j
}

func (h *TimerHeap) Push(x interface{}) {
	timer := x.(*Timer)
	*h = append(*h, timer)
}

func (h *TimerHeap) Pop() interface{} {
	old := *h
	n := len(old)
	timer := old[n-1]
	*h = old[0 : n-1]
	return timer
}

type EventLoop struct {
	microtaskQueue chan func()
	ioQueue        chan func()
	checkQueue     chan func()
	closeQueue     chan func()
	timers         TimerHeap
	wg             sync.WaitGroup
}

func NewEventLoop() *EventLoop {
	el := &EventLoop{
		microtaskQueue: make(chan func(), 100),
		ioQueue:        make(chan func(), 100),
		checkQueue:     make(chan func(), 100),
		closeQueue:     make(chan func(), 100),
		timers:         TimerHeap{},
	}
	heap.Init(&el.timers)
	return el
}

func (el *EventLoop) Run() {
	for {
		el.processMicrotasks()
		el.processTimers()
		el.processIOQueue()
		el.processCheckQueue()
		el.processCloseQueue()

		if el.isIdle() {
			break
		}
	}
}

func (el *EventLoop) processMicrotasks() {
	for len(el.microtaskQueue) > 0 {
		task := <-el.microtaskQueue
		task()
	}
}

func (el *EventLoop) processTimers() {
	for el.timers.Len() > 0 {
		timer := heap.Pop(&el.timers).(*Timer)
		if time.Until(timer.expiration) > 0 {
			time.Sleep(time.Until(timer.expiration))
		}
		timer.task()
	}
}

func (el *EventLoop) processIOQueue() {
	for len(el.ioQueue) > 0 {
		task := <-el.ioQueue
		task()
	}
}

func (el *EventLoop) processCheckQueue() {
	for len(el.checkQueue) > 0 {
		task := <-el.checkQueue
		task()
	}
}

func (el *EventLoop) processCloseQueue() {
	for len(el.closeQueue) > 0 {
		task := <-el.closeQueue
		task()
	}
}

func (el *EventLoop) isIdle() bool {
	return len(el.microtaskQueue) == 0 && len(el.ioQueue) == 0 && len(el.checkQueue) == 0 && len(el.closeQueue) == 0 && el.timers.Len() == 0
}

func EventLoopMain() {
	eventLoop := NewEventLoop()

	eventLoop.microtaskQueue <- func() { fmt.Println("Microtask 1") }
	heap.Push(&eventLoop.timers, &Timer{expiration: time.Now().Add(2 * time.Second), task: func() { fmt.Println("Timer 1 executed") }})
	eventLoop.ioQueue <- func() { fmt.Println("I/O Operation executed") }
	eventLoop.checkQueue <- func() { fmt.Println("Check phase executed") }
	eventLoop.closeQueue <- func() { fmt.Println("Close phase executed") }
	eventLoop.microtaskQueue <- func() { fmt.Println("Microtask 2") }

	eventLoop.Run()
	fmt.Println("Event loop finished")
}
