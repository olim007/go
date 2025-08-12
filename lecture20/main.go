package main

import (
	"context"
	"log"
	"math/rand"
	"time"
)

func main() {

	root := context.Background()
	ctx, cancel := context.WithCancel(root)
	ch := make(chan int)
	defer cancel()
	for i := 0; i < 5; i++ {
		go func(ctx context.Context, index int, ch chan<- int) {
			wait := rand.Intn(10)
			log.Printf("%d wait for %d", index, wait)
			select {
			case <-ctx.Done():
				log.Printf("%d canceled", index)
			case <-time.After(time.Second * time.Duration(wait)):
				ch <- index
				log.Printf("%d done with %d", index, wait)
			}
		}(ctx, i, ch)

		winner := <-ch
		cancel()
		log.Print(winner)
		<-time.After(time.Second)
	}

	// root := context.Background()
	// ctx, _ := context.WithTimeout(root, time.Second * 2)

	// log.Print("now")
	// for i := 0; i < 5; i++ {
	// 	go func(ctx context.Context, index int) {
	// 		<- ctx.Done()
	// 		log.Printf("done %d", index)
	// 		return
	// 	} (ctx, i)
	// }

	// <- ctx.Done()
	// <- time.After(time.Second)
	// log.Print("done")

	// root := context.Background()
	// log.Print()
	// log.Print(root)
	// ctx, _ := context.WithDeadline(root, time.Now().Add(time.Microsecond * 10))
	// log.Print(ctx)
	// log.Print(ctx.Deadline())
	// log.Print(ctx)
	// <- ctx.Done()
	// log.Print(ctx)
	// log.Print(ctx.Deadline())
	// log.Print(ctx)
	// log.Print(ctx.Err())
	// log.Print(ctx)
	// log.Print(ctx.Err() == context.Canceled)
	// log.Print(ctx)

	// cnl := make(cancel.Cnl)

	// go func(cnl cancel.Cnl) {
	// 	for {
	// 		select {
	// 		case <-cnl:
	// 			log.Print("goroutine canceled")
	// 			return
	// 		case <-time.After(time.Second):
	// 			log.Print("tick")
	// 		}
	// 	}
	// }(cnl)

	// <-time.After(time.Second * 4)
	// log.Print("calling cancel")
	// cnl.Cancel()
	// <- time.After(time.Microsecond)

	// root := context.Background()
	// ctx, cancel := context.WithCancel(root)

	// go func(ctx context.Context) {
	// 	for {
	// 		select {
	// 		case <-ctx.Done():
	// 			log.Print("done")
	// 			return
	// 		case <-time.After(time.Second):
	// 			log.Print("tick")
	// 		}
	// 	}
	// }(ctx)

	// <-time.After(time.Second * 3)
	// log.Print("cancel")
	// cancel()
	// <-time.After(time.Millisecond)
	// log.Print(ctx.Err())
	// cancel()
	// log.Print(ctx.Err())
	// log.Print(ctx.Err() == context.Canceled)
	// log.Print(root.Err())

	// ctx := context.Background()
	// log.Print()
	// log.Print(ctx.Deadline())
	// log.Print(ctx.Err())

}
