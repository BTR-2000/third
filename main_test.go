package main

import (
	"library/models"
	"library/repository"
	"testing"
)

func TestAdd(t *testing.T) {
	memory := repository.NewInMemoryRepository()

	err := memory.Add(models.Book{})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	if len(memory.Books) != 1 {
		t.Errorf("Ожидаемое количество книг - 1, по факту имеем - %d", len(memory.Books))
	}
}

func TestAddDuplicate(t *testing.T) {
	memory := repository.NewInMemoryRepository()
	err := memory.Add(models.Book{ID: 1})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	err = memory.Add(models.Book{ID: 1})
	if err == nil {
		t.Errorf("Ожидалась ошибка при повторном добавлении книги с одинаковым id")
	}
}

func TestBorrow(t *testing.T) {
	memory := repository.NewInMemoryRepository()
	err := memory.Add(models.Book{ID: 1})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	err = memory.Borrow(1)
	if err != nil {
		t.Errorf("Ошибка: %v", err)
	}
	book, _ := memory.GetByID(1)
	if !book.IsBorrowed {
		t.Errorf("Ошибка - книга должна быть взята с библиотеки , но она на месте")
	}
}

func TestBorrowAlreadyBorrowed(t *testing.T) {
	memory := repository.NewInMemoryRepository()
	err := memory.Add(models.Book{ID: 1})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	err = memory.Borrow(1)
	if err != nil {
		t.Errorf("Ошибка: %v", err)
	}
	err = memory.Borrow(1)
	if err == nil {
		t.Errorf("Ожидалась ошибка при повторном взятии книги!")
	}
}

func TestReturn(t *testing.T) {
	memory := repository.NewInMemoryRepository()
	err := memory.Add(models.Book{ID: 1, IsBorrowed: true})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	err = memory.Return(1)
	if err != nil {
		t.Errorf("Ошибка при возврате книги в библиотеку")
	}
	book, _ := memory.GetByID(1)

	if book.IsBorrowed {
		t.Errorf("Ошибка: не вернулась книга обратно в библиотеку")
	}
}

func TestGetByIDNotFound(t *testing.T) {
	memory := repository.NewInMemoryRepository()
	err := memory.Add(models.Book{ID: 1})
	if err != nil {
		t.Errorf("Неожиданная ошибка: %v", err)
	}

	_, err = memory.GetByID(1)
	if err != nil {
		t.Errorf("Ошибка: %v", err)
	}

	// ищем несуществующую книгу
	_, err = memory.GetByID(500)
	if err == nil {
		t.Errorf("Ожидалась ошибка при поиске несуществующей книги")
	}
}
