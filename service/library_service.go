package service

import (
	"fmt"
	"library-management-system/domain"
	"library-management-system/repository"
	"sort"
)

// LibraryService handles all library operations
type LibraryService struct {
	bookRepo           repository.BookRepository
	memberRepo         repository.MemberRepository
	nextBookID         int
	nextMemberID       int
	waitingListService *WaitingListService
}

// NewLibraryService creates a new library service
func NewLibraryService(bookRepo repository.BookRepository, memberRepo repository.MemberRepository) *LibraryService {
	return &LibraryService{
		bookRepo:           bookRepo,
		memberRepo:         memberRepo,
		nextBookID:         1,
		nextMemberID:       1,
		waitingListService: &WaitingListService{waitingLists: make(map[int][]int)},
	}
}

// AddBook adds a new book to the library
func (s *LibraryService) AddBook(title, author string, copies int) string {
	book := domain.NewBook(s.nextBookID, title, author, copies)
	s.bookRepo.Add(book)
	s.nextBookID++

	copyText := "copy"
	if copies > 1 {
		copyText = "copies"
	}

	return fmt.Sprintf("Book \"%s\" by %s added with book ID %d (%d %s)", title, author, book.ID, copies, copyText)
}

// RegisterMember registers a new library member
func (s *LibraryService) RegisterMember(name string) string {
	member := domain.NewMember(s.nextMemberID, name)
	s.memberRepo.Add(member)
	s.nextMemberID++

	return fmt.Sprintf("Member registered with member ID %d: %s", member.ID, name)
}

// BorrowBook allows a member to borrow a book
func (s *LibraryService) BorrowBook(memberID, bookID int, isAutoReservation bool) string {
	// Check if member exists
	member, err := s.memberRepo.FindByID(memberID)
	if err != nil {
		return fmt.Sprintf("Member ID %d not found", memberID)
	}

	// Check if book exists
	book, err := s.bookRepo.FindByID(bookID)
	if err != nil {
		return fmt.Sprintf("Book ID %d not found", bookID)
	}

	// Check if member has reached borrowing limit
	if !member.CanBorrow() {
		return "Cannot borrow book: Borrowing limit reached"
	}

	// Check if book is available
	if !book.CanBorrow() {
		s.waitingListService.AddMemeberToWaitingList(bookID, memberID)
		return "Cannot borrow book: No copies available"
	}

	// Perform borrowing
	book.Borrow()
	member.BorrowBook(bookID)
	if isAutoReservation {
		return fmt.Sprintf("Book \"%s\" automatically reserved for member %d from waiting list\n", book.Title, memberID)
	}

	return fmt.Sprintf("Book \"%s\" borrowed by member %d", book.Title, memberID)
}

// ReturnBook allows a member to return a borrowed book
func (s *LibraryService) ReturnBook(memberID, bookID int) string {
	// Check if member exists
	member, err := s.memberRepo.FindByID(memberID)
	if err != nil {
		return fmt.Sprintf("Member ID %d not found", memberID)
	}

	// Check if book exists
	book, err := s.bookRepo.FindByID(bookID)
	if err != nil {
		return fmt.Sprintf("Book ID %d not found", bookID)
	}

	// Check if member has borrowed this book
	if !member.HasBorrowed(bookID) {
		return "Cannot return book: Book not borrowed by this member"
	}

	// Perform return
	book.Return()
	member.ReturnBook(bookID)
	nextMemeber, found := s.waitingListService.GetWaitingList(bookID)
	if found {
		fmt.Printf("Book \"%s\" is now available and will be automatically reserved for member %d from waiting list\n", book.Title, nextMemeber)
		fmt.Print(s.BorrowBook(nextMemeber, bookID, true))
	}

	return fmt.Sprintf("Book \"%s\" returned by member %d", book.Title, memberID)
}

// CheckAvailability checks how many copies of a book are available
func (s *LibraryService) CheckAvailability(bookID int) string {
	book, err := s.bookRepo.FindByID(bookID)
	if err != nil {
		return fmt.Sprintf("Book ID %d not found", bookID)
	}

	copyText := "copy"
	if book.AvailableCopies != 1 {
		copyText = "copies"
	}

	return fmt.Sprintf("Book ID %d availability: %d %s available", bookID, book.AvailableCopies, copyText)
}

// DisplayMemberBooks shows all books borrowed by a member
func (s *LibraryService) DisplayMemberBooks(memberID int) string {
	member, err := s.memberRepo.FindByID(memberID)
	if err != nil {
		return fmt.Sprintf("Member ID %d not found", memberID)
	}

	if len(member.BorrowedBooks) == 0 {
		return fmt.Sprintf("Member %d books: None", memberID)
	}

	// Get book IDs and sort them
	bookIDs := make([]int, 0, len(member.BorrowedBooks))
	for bookID := range member.BorrowedBooks {
		bookIDs = append(bookIDs, bookID)
	}
	sort.Ints(bookIDs)

	// Build the output string
	result := fmt.Sprintf("Member %d books: ", memberID)
	for i, bookID := range bookIDs {
		book, err := s.bookRepo.FindByID(bookID)
		if err != nil {
			continue
		}
		if i > 0 {
			result += ", "
		}
		result += fmt.Sprintf("\"%s\" (ID: %d)", book.Title, book.ID)
	}

	return result
}

// DisplayLibraryStatus shows overall library statistics
func (s *LibraryService) DisplayLibraryStatus() string {
	books := s.bookRepo.GetAll()

	totalBooks := 0
	availableBooks := 0

	for _, book := range books {
		totalBooks += book.TotalCopies
		availableBooks += book.AvailableCopies
	}

	borrowedBooks := totalBooks - availableBooks

	return fmt.Sprintf("Library Status - Total books: %d, Borrowed: %d, Available: %d", totalBooks, borrowedBooks, availableBooks)
}
