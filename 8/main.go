package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

// Задание 8
// Сделать кастомную waitGroup на семафоре, не используя sync.WaitGroup.

// Напишите unit тесты к созданным функциям

type WaitingGroup struct {
	counter  int
	lockChan chan struct{}
	ready    chan struct{}
}

func NewWaitingGroup() *WaitingGroup {
	result := new(WaitingGroup)
	result.lockChan = make(chan struct{}, 1)
	return result
}

func (wg *WaitingGroup) Add(delta int) {
	wg.lock()
	defer wg.unlock()

	wg.counter += delta

	switch {
	case wg.counter == 0 && delta < 0:
		close(wg.ready)
	case wg.counter == delta && delta > 0:
		wg.ready = make(chan struct{})
	case wg.counter < 0:
		panic("WaitingGroup: negative counter")
	}
}

func (wg *WaitingGroup) Done() {
	wg.Add(-1)
}

func (wg *WaitingGroup) Wait() {
	wg.lock()
	counter := wg.counter
	ready := wg.ready
	wg.unlock()

	if counter > 0 {
		<-ready
	}
}

func (wg *WaitingGroup) lock() {
	wg.lockChan <- struct{}{}
}

func (wg *WaitingGroup) unlock() {
	<-wg.lockChan
}

func main() {
	fmt.Printf("Starting main: %v\n", time.Now())
	wg := NewWaitingGroup()

	for i := range 5 {
		wg.Add(1)
		index := i

		go func() {
			defer wg.Done()
			fmt.Printf("Goroutine #%d starting: %v\n", index, time.Now())
			time.Sleep(time.Duration(rand.IntN(500)) * time.Millisecond)
			fmt.Printf("Goroutine #%d finishing: %v\n", index, time.Now())
		}()
	}

	wg.Wait()
	fmt.Printf("Finishing main: %v\n", time.Now())
}
