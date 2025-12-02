package main

import (
	"fmt"
	"time"
)

func logger(logs <-chan string) {
	for msg := range logs {
		fmt.Printf("[LOG]: %s\n", msg)
	}
}

func main() {
	logCh := make(chan string, 5)

	go logger(logCh)

	logCh <- "Сервер запущен"
	logCh <- "Подключение к базе данных"
	logCh <- "Кэш инициализирован"
	logCh <- "Маршруты зарегистрированы"
	logCh <- "Сервер слушает порт 8080"
	logCh <- "Новый пользователь подключился"
	logCh <- "Запрос на /api/data получен"
	logCh <- "Запрос обработан успешно"

	time.Sleep(2 * time.Second)

	fmt.Println("Основная программа завершена")
}
