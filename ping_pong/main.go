package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"
)

// ping sends a timestamped "ping" message on ch about once a second until ctx
// is canceled. The chan<- type means this function can only send on ch.
func ping(ctx context.Context, ch chan<- string, id int) {
	// Runs when ping returns.
	defer log.Printf("ping %d: stopped", id)

	for {
		// select blocks until one case can proceed. If both can, one is
		// picked at random, so Done has no priority over the send.
		select {
		case <-ctx.Done():
			// The Done channel is closed on cancellation, so this receive
			// no longer blocks.
			log.Printf("ping %d: got done signal", id)
			return
		// The message is built on entering the select, so its timestamp is
		// when the send was first offered. ch is unbuffered, so the send
		// completes only when a receiver takes the message.
		case ch <- fmt.Sprintf("ping [%d] %v", id, time.Now()):
			// Sleep ignores ctx: cancellation is noticed only after waking.
			time.Sleep(1 * time.Second)
		}
	}
}

// pong works like ping, but sends "pong" messages on the same kind of channel.
func pong(ctx context.Context, ch chan<- string, id int) {
	defer log.Printf("pong %d: stopped", id)

	for {
		select {
		case <-ctx.Done():
			log.Printf("pong %d: got done signal", id)
			return
		case ch <- fmt.Sprintf("pong [%d] %v", id, time.Now()):
			time.Sleep(1 * time.Second)
		}
	}
}

// main runs ping and pong concurrently for about 5 seconds, prints their
// messages, and exits only after both have stopped.
func main() {
	// ctx is canceled automatically after 5 seconds.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	// Releases the context's resources when main returns.
	defer cancel()

	// Unbuffered channel shared by both senders.
	pinger := make(chan string)

	// wg tracks the two sender goroutines. wg.Go starts each one and marks it
	// finished when its function returns.
	var wg sync.WaitGroup

	for i := range 2 {
		id := i + 1
		wg.Go(func() { ping(ctx, pinger, id) })
		wg.Go(func() { pong(ctx, pinger, id) })
	}

	// Close pinger only after both senders have returned, because sending on a
	// closed channel panics. This runs in its own goroutine so that main can
	// go on to receive in the meantime.
	go func() {
		wg.Wait()
		close(pinger)
	}()

	// Receive messages until pinger is closed.
	for msg := range pinger {
		log.Printf("main: message received: %s", msg)
	}

	log.Println("main: done")

}
