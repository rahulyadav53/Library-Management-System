package domain

import "errors"

// Domain errors
var (
	ErrBookNotFound          = errors.New("book not found")
	ErrMemberNotFound        = errors.New("member not found")
	ErrNoAvailableCopies     = errors.New("no copies available")
	ErrBorrowingLimitReached = errors.New("borrowing limit reached")
	ErrBookNotBorrowedByMember = errors.New("book not borrowed by member")
	ErrInvalidBookID         = errors.New("invalid book ID")
	ErrInvalidMemberID       = errors.New("invalid member ID")
)
