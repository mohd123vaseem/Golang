package main

import (
	"fmt"
	"sync"
)

// Receive-only channel parameter (<-chan int). If you remove the "<-" sign channel can both send and recieve
func receiver(ch <-chan int, wg *sync.WaitGroup) {
	defer wg.Done()

	val, isChannelOpen := <-ch
    fmt.Print(val,",")
	if(isChannelOpen==false){
	fmt.Println("Channel open:", isChannelOpen) //bcoz if you close the channel before sending anything it sends 0 ,so to differentiate that.
	
	return
	}else{

		for val :=range ch{

			fmt.Print(val,",")
		}
	}
}

// Send-only channel parameter (chan<- int). If you remove the "<-" sign channel can both send and recieve
func sender(ch chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()

	ch <- 5
	ch <- 6
	ch <- 7
	ch <- 8
	ch <- 9
	ch <- 10
	close(ch)
}

func main() {
	fmt.Println("Channels in golang - LearnCodeOnline.in")

	// Buffered channel with capacity 2
	myCh := make(chan int, 5)
	wg := &sync.WaitGroup{}

	wg.Add(2)
	go receiver(myCh, wg)
	go sender(myCh, wg)

	wg.Wait()
}


