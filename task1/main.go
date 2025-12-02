package main

import (
	"fmt"
	"time"
)

func main() {
	logCh := make(chan string, 5)
	go logger(logCh)
	for i := 0; i < 8; i++ {
		logCh <- fmt.Sprintf("Message %d", i)
	}
	time.Sleep(2 * time.Second)
}
