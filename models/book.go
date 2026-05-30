package models

import "fmt"

type Book struct {
	ID         int
	Title      string
	Author     string
	IsBorrowed bool
}

func (b *Book) String() string {
	if b.IsBorrowed {
		return fmt.Sprintf("ID: %d. '%s' - %s (взята)", b.ID, b.Title, b.Author)
	}
	return fmt.Sprintf("ID: %d. '%s' - %s (доступна)", b.ID, b.Title, b.Author)
}
