package repository

import (
	"library-management-system/domain"
	"sync"
)

// InMemoryBookRepository implements BookRepository with in-memory storage
type InMemoryBookRepository struct {
	mu    sync.RWMutex
	books map[int]*domain.Book
}

// NewInMemoryBookRepository creates a new in-memory book repository
func NewInMemoryBookRepository() *InMemoryBookRepository {
	return &InMemoryBookRepository{
		books: make(map[int]*domain.Book),
	}
}

// Add adds a book to the repository
func (r *InMemoryBookRepository) Add(book *domain.Book) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.books[book.ID] = book
	return nil
}

// FindByID finds a book by its ID
func (r *InMemoryBookRepository) FindByID(id int) (*domain.Book, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	book, exists := r.books[id]
	if !exists {
		return nil, domain.ErrBookNotFound
	}
	return book, nil
}

// GetAll returns all books
func (r *InMemoryBookRepository) GetAll() []*domain.Book {
	r.mu.RLock()
	defer r.mu.RUnlock()

	books := make([]*domain.Book, 0, len(r.books))
	for _, book := range r.books {
		books = append(books, book)
	}
	return books
}

// InMemoryMemberRepository implements MemberRepository with in-memory storage
type InMemoryMemberRepository struct {
	mu      sync.RWMutex
	members map[int]*domain.Member
}

// NewInMemoryMemberRepository creates a new in-memory member repository
func NewInMemoryMemberRepository() *InMemoryMemberRepository {
	return &InMemoryMemberRepository{
		members: make(map[int]*domain.Member),
	}
}

// Add adds a member to the repository
func (r *InMemoryMemberRepository) Add(member *domain.Member) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.members[member.ID] = member
	return nil
}

// FindByID finds a member by their ID
func (r *InMemoryMemberRepository) FindByID(id int) (*domain.Member, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	member, exists := r.members[id]
	if !exists {
		return nil, domain.ErrMemberNotFound
	}
	return member, nil
}

// GetAll returns all members
func (r *InMemoryMemberRepository) GetAll() []*domain.Member {
	r.mu.RLock()
	defer r.mu.RUnlock()

	members := make([]*domain.Member, 0, len(r.members))
	for _, member := range r.members {
		members = append(members, member)
	}
	return members
}
