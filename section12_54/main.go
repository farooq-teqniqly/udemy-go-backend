package main

import (
	"fmt"
	"time"
)

func unbufferedChannelExample() {
	messages := make(chan string)

	go func() {
		fmt.Println("sending message to unbuffered channel")
		messages <- "hello from unbuffered channel"
	}()

	go func() {
		fmt.Println("sending message to unbuffered channel")
		messages <- "hello from unbuffered channel"
	}()

	time.Sleep(1 * time.Second)

	fmt.Println("about to get message from unbuffered channel")

	receivedMessage := <-messages
	fmt.Println(receivedMessage)

	receivedMessage = <-messages
	fmt.Println(receivedMessage)
}

func bufferedChannelExample() {
	const bufSize = 3
	messages := make(chan string, bufSize)

	fmt.Println("sending messages to channel")

	for i := range bufSize {
		messages <- fmt.Sprintf("message #%d", i+1)
	}

	fmt.Println(<-messages)
	fmt.Println(<-messages)
	fmt.Println(<-messages)
}

func syncTwoChannelsExample() {
	jobIds := make(chan int, 5)
	done := make(chan bool)

	go func() {
		for {
			jobId, ok := <-jobIds

			if ok {
				fmt.Printf("Got job id: %d\n", jobId)
			} else {
				fmt.Println("channel closed")
				done <- true
				return
			}
		}
	}()

	for i := range 100 {
		jobIds <- i
		fmt.Printf("sending job id: %d\n", i)
	}

	close(jobIds)
	<-done
}

func main() {
	// unbufferedChannelExample()
	//bufferedChannelExample()
	syncTwoChannelsExample()
}
