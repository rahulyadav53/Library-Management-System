package domain

const MaxBorrowingLimit = 3

// Member represents a library member
type Member struct {
	ID           int
	Name         string
	BorrowedBooks map[int]bool // bookID -> borrowed status
}

// NewMember creates a new member instance
func NewMember(id int, name string) *Member {
	return &Member{
		ID:           id,
		Name:         name,
		BorrowedBooks: make(map[int]bool),
	}
}

// CanBorrow checks if member can borrow more books
func (m *Member) CanBorrow() bool {
	return len(m.BorrowedBooks) < MaxBorrowingLimit
}

// BorrowBook adds a book to member's borrowed list
func (m *Member) BorrowBook(bookID int) {
	m.BorrowedBooks[bookID] = true
}

// ReturnBook removes a book from member's borrowed list
func (m *Member) ReturnBook(bookID int) {
	delete(m.BorrowedBooks, bookID)
}

// HasBorrowed checks if member has borrowed a specific book
func (m *Member) HasBorrowed(bookID int) bool {
	return m.BorrowedBooks[bookID]
}

// GetBorrowedBookCount returns the number of books borrowed
func (m *Member) GetBorrowedBookCount() int {
	return len(m.BorrowedBooks)
}
