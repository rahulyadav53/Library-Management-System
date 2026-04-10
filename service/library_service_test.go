package service

import (
	"library-management-system/repository"
	"strings"
	"testing"
)

func setupTestService() *LibraryService {
	bookRepo := repository.NewInMemoryBookRepository()
	memberRepo := repository.NewInMemoryMemberRepository()
	return NewLibraryService(bookRepo, memberRepo)
}

func TestAddBook(t *testing.T) {
	service := setupTestService()

	tests := []struct {
		name    string
		title   string
		author  string
		copies  int
		wantID  int
		wantMsg string
	}{
		{
			name:    "single copy",
			title:   "1984",
			author:  "George Orwell",
			copies:  1,
			wantID:  1,
			wantMsg: "Book \"1984\" by George Orwell added with book ID 1 (1 copy)",
		},
		{
			name:    "multiple copies",
			title:   "The Great Gatsby",
			author:  "F. Scott Fitzgerald",
			copies:  2,
			wantID:  2,
			wantMsg: "Book \"The Great Gatsby\" by F. Scott Fitzgerald added with book ID 2 (2 copies)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.AddBook(tt.title, tt.author, tt.copies)
			if got != tt.wantMsg {
				t.Errorf("AddBook() = %v, want %v", got, tt.wantMsg)
			}
		})
	}
}

func TestRegisterMember(t *testing.T) {
	service := setupTestService()

	tests := []struct {
		name       string
		memberName string
		wantID     int
		wantMsg    string
	}{
		{
			name:       "first member",
			memberName: "Alice Johnson",
			wantID:     1,
			wantMsg:    "Member registered with member ID 1: Alice Johnson",
		},
		{
			name:       "second member",
			memberName: "Bob Smith",
			wantID:     2,
			wantMsg:    "Member registered with member ID 2: Bob Smith",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := service.RegisterMember(tt.memberName)
			if got != tt.wantMsg {
				t.Errorf("RegisterMember() = %v, want %v", got, tt.wantMsg)
			}
		})
	}
}

func TestBorrowBook_Success(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)
	service.RegisterMember("Alice Johnson")

	result := service.BorrowBook(1, 1)
	expected := "Book \"The Great Gatsby\" borrowed by member 1"

	if result != expected {
		t.Errorf("BorrowBook() = %v, want %v", result, expected)
	}
}

func TestBorrowBook_InvalidMember(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)

	result := service.BorrowBook(999, 1)
	expected := "Member ID 999 not found"

	if result != expected {
		t.Errorf("BorrowBook() = %v, want %v", result, expected)
	}
}

func TestBorrowBook_InvalidBook(t *testing.T) {
	service := setupTestService()
	service.RegisterMember("Alice Johnson")

	result := service.BorrowBook(1, 999)
	expected := "Book ID 999 not found"

	if result != expected {
		t.Errorf("BorrowBook() = %v, want %v", result, expected)
	}
}

func TestBorrowBook_NoAvailableCopies(t *testing.T) {
	service := setupTestService()
	service.AddBook("1984", "George Orwell", 1)
	service.RegisterMember("Alice Johnson")
	service.RegisterMember("Bob Smith")

	// First borrow should succeed
	service.BorrowBook(1, 1)

	// Second borrow should fail
	result := service.BorrowBook(2, 1)
	expected := "Cannot borrow book: No copies available"

	if result != expected {
		t.Errorf("BorrowBook() = %v, want %v", result, expected)
	}
}

func TestBorrowBook_BorrowingLimitReached(t *testing.T) {
	service := setupTestService()
	service.AddBook("Book1", "Author1", 1)
	service.AddBook("Book2", "Author2", 1)
	service.AddBook("Book3", "Author3", 1)
	service.AddBook("Book4", "Author4", 1)
	service.RegisterMember("Alice Johnson")

	// Borrow 3 books (max limit)
	service.BorrowBook(1, 1)
	service.BorrowBook(1, 2)
	service.BorrowBook(1, 3)

	// Fourth borrow should fail
	result := service.BorrowBook(1, 4)
	expected := "Cannot borrow book: Borrowing limit reached"

	if result != expected {
		t.Errorf("BorrowBook() = %v, want %v", result, expected)
	}
}

func TestReturnBook_Success(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)
	service.RegisterMember("Alice Johnson")
	service.BorrowBook(1, 1)

	result := service.ReturnBook(1, 1)
	expected := "Book \"The Great Gatsby\" returned by member 1"

	if result != expected {
		t.Errorf("ReturnBook() = %v, want %v", result, expected)
	}
}

func TestReturnBook_NotBorrowed(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)
	service.RegisterMember("Alice Johnson")

	result := service.ReturnBook(1, 1)
	expected := "Cannot return book: Book not borrowed by this member"

	if result != expected {
		t.Errorf("ReturnBook() = %v, want %v", result, expected)
	}
}

func TestCheckAvailability(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)

	tests := []struct {
		name     string
		setup    func()
		bookID   int
		expected string
	}{
		{
			name:     "all copies available",
			setup:    func() {},
			bookID:   1,
			expected: "Book ID 1 availability: 2 copies available",
		},
		{
			name: "one copy borrowed",
			setup: func() {
				service.RegisterMember("Alice Johnson")
				service.BorrowBook(1, 1)
			},
			bookID:   1,
			expected: "Book ID 1 availability: 1 copy available",
		},
		{
			name:     "invalid book",
			setup:    func() {},
			bookID:   999,
			expected: "Book ID 999 not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setup()
			result := service.CheckAvailability(tt.bookID)
			if result != tt.expected {
				t.Errorf("CheckAvailability() = %v, want %v", result, tt.expected)
			}
		})
	}
}

func TestDisplayMemberBooks(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)
	service.AddBook("1984", "George Orwell", 1)
	service.RegisterMember("Alice Johnson")
	service.BorrowBook(1, 1)
	service.BorrowBook(1, 2)

	result := service.DisplayMemberBooks(1)

	// Check if result contains both books
	if !strings.Contains(result, "\"The Great Gatsby\" (ID: 1)") {
		t.Errorf("DisplayMemberBooks() should contain The Great Gatsby, got %v", result)
	}
	if !strings.Contains(result, "\"1984\" (ID: 2)") {
		t.Errorf("DisplayMemberBooks() should contain 1984, got %v", result)
	}
}

func TestDisplayLibraryStatus(t *testing.T) {
	service := setupTestService()
	service.AddBook("The Great Gatsby", "F. Scott Fitzgerald", 2)
	service.AddBook("1984", "George Orwell", 1)
	service.RegisterMember("Alice Johnson")
	service.BorrowBook(1, 1)
	service.BorrowBook(1, 2)

	result := service.DisplayLibraryStatus()
	expected := "Library Status - Total books: 3, Borrowed: 2, Available: 1"

	if result != expected {
		t.Errorf("DisplayLibraryStatus() = %v, want %v", result, expected)
	}
}
