package repository

import (
	"fmt"
	"library/models"
)

type Repository interface {
	Add(book models.Book) error // ошибка если id занят
	GetByID(id int) (models.Book, error)
	Borrow(id int) error
	Return(id int) error
	List() []models.Book
}

type InMemoryRepository struct {
	Books map[int]models.Book
}

func NewInMemoryRepository() *InMemoryRepository {
	return &InMemoryRepository{Books: make(map[int]models.Book)}
}

func (rep *InMemoryRepository) Add(book models.Book) error {
	if _, ok := rep.Books[book.ID]; ok {
		return fmt.Errorf("Книга с таким id = %d уже существует", book.ID)
	}
	rep.Books[book.ID] = book
	return nil
}

func (rep *InMemoryRepository) GetByID(id int) (models.Book, error) {
	if book, ok := rep.Books[id]; ok {
		return book, nil
	}
	return models.Book{}, fmt.Errorf("Книги с id = %d не существует", id)
}

func (rep *InMemoryRepository) Borrow(id int) error {
	book, ok := rep.Books[id]
	if !ok {
		return fmt.Errorf("Книги с id = %d не существует", id)
	}
	if book.IsBorrowed {
		return fmt.Errorf("Книгу с id = %d уже взяли", id)
	}

	book.IsBorrowed = true
	rep.Books[id] = book
	return nil
}

func (rep *InMemoryRepository) Return(id int) error {
	book, ok := rep.Books[id]
	if !ok {
		return fmt.Errorf("Книги с id = %d не существует", id)
	}

	if !book.IsBorrowed {
		return fmt.Errorf("Книгу с id = %d уже вернули в баблиотеку", id)
	}

	book.IsBorrowed = false
	rep.Books[id] = book
	return nil
}

func (rep *InMemoryRepository) List() []models.Book {
	books := make([]models.Book, 0, len(rep.Books))
	for _, v := range rep.Books {
		books = append(books, v)
	}
	return books
}
