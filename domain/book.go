package domain

// Book represents a book in the library
type Book struct {
	ID              int
	Title           string
	Author          string
	TotalCopies     int
	AvailableCopies int
}

// NewBook creates a new book instance
func NewBook(id int, title, author string, copies int) *Book {
	return &Book{
		ID:              id,
		Title:           title,
		Author:          author,
		TotalCopies:     copies,
		AvailableCopies: copies,
	}
}

// CanBorrow checks if the book has available copies
func (b *Book) CanBorrow() bool {
	return b.AvailableCopies > 0
}

// Borrow decrements the available copies
func (b *Book) Borrow() {
	if b.AvailableCopies > 0 {
		b.AvailableCopies--
	}
}

// Return increments the available copies
func (b *Book) Return() {
	if b.AvailableCopies < b.TotalCopies {
		b.AvailableCopies++
	}
}
