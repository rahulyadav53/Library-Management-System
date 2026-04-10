package repository

import "library-management-system/domain"

// BookRepository defines operations for book storage
type BookRepository interface {
	Add(book *domain.Book) error
	FindByID(id int) (*domain.Book, error)
	GetAll() []*domain.Book
}

// MemberRepository defines operations for member storage
type MemberRepository interface {
	Add(member *domain.Member) error
	FindByID(id int) (*domain.Member, error)
	GetAll() []*domain.Member
}
