package main

import (
	"log"
	"sync"
	"time"
)

// "log"
// "time"

// func tick(done chan struct{}) {
// 	for {
// 		select {
// 		case <- done:
// 			return
// 		case <- time.After(time.Second):
// 			log.Print("tick")
// 		}
// 	}
// }

func tick() <- chan int {
	ch := make(chan int)

	go func() {
		for i := 0; i < 10; i++ {
			ch <- i
			log.Print("main length ch = ", len(ch))
		}
		log.Print("main length ch = ", len(ch))
		close(ch)
	} ()
	log.Print("main length ch = ", len(ch))
	return ch
}

func main() {
	ch := tick()
	log.Print("main length ch = ", len(ch))
	for i := range ch {
		log.Print("i = ", i)
	}
	log.Print("main length ch = ", len(ch))

	wg := sync.WaitGroup{}
	wg.Add(20)
	for i := 0; i < 20; i++ {
		<- time.After(time.Second)
		wg.Done()
	}
	wg.Wait()
	// done := make(chan struct{})



	// go tick(done)
	// <- time.After(time.Second * 10)
	// done <- struct{}{}
	// wg.Wait()
	// log.Print("main")
	// log.Print(len(done))

	// done <- struct{}{}
	// log.Print(len(done))

	// <- done
	// log.Print("done")
}
