package main

import (
	"fmt"
)

func generate(ch chan<- int, n int) {
	for i := 1; i <= n; i++ {
		ch <- i
	}
	close(ch)
}

func main() {
	myCh := make(chan int)

	go generate(myCh, 10)

	sum := 0

	for v := range myCh {
		sum += v
		fmt.Printf("Получено число: %d\n", v)
	}

	fmt.Printf("Сумма чисел от 1 до 10: %d\n", sum)
}
