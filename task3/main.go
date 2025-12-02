package main

import "fmt"

func main() {
	ch := make(chan int)
	go func() {
		ch <- 1
		ch <- 2
		ch <- 3
		close(ch)
	}()

	fmt.Println(<-ch)
	fmt.Println(<-ch)
	fmt.Println(<-ch)

	v, ok := <-ch
	if !ok {
		fmt.Println("Канал закрыт")
		return
	}
	fmt.Println(v)
}
