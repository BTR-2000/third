package main

import (
	"fmt"
	"library/models"
	"library/repository"
	"log"
)

func main() {
	memory := repository.NewInMemoryRepository()

	err := memory.Add(models.Book{
		ID:         1,
		Title:      "Война и мир",
		Author:     "Толстой",
		IsBorrowed: true})

	if err != nil {
		fmt.Println(err)
	}

	if err = memory.Add(models.Book{
		ID:         1,
		Title:      "Sem",
		Author:     "Достоевский",
		IsBorrowed: false}); err != nil {
		fmt.Println(err)
	}

	err = memory.Add(models.Book{
		ID:         2,
		Title:      "Бегущий за ветром",
		Author:     "Хоссейни",
		IsBorrowed: true})
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println("Берем данные о книге с id = 2")
	book, err := memory.GetByID(2)
	if err != nil {
		log.Fatal("Ошибка:", err)
	}
	fmt.Println(book.String() + "\n")

	if err = memory.Return(2); err != nil {
		log.Fatal("Ошибка:", err)
	}
	fmt.Println("Берем книгу с библиотеки id = 2")

	err = memory.Borrow(2)
	if err != nil {
		log.Fatal("Ошибка:", err)
	}

	fmt.Println("Возвращаем книгу обратно")
	if err = memory.Return(2); err != nil {
		log.Fatal("Ошибка:", err)
	}

	fmt.Println("Получаем все книги которые есть у нас в базе:")
	books := memory.List()
	for _, b := range books {
		fmt.Printf("ID: %d. '%s' - %s\n", b.ID, b.Title, b.Author)
	}
}
