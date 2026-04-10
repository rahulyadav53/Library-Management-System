# Library Management System

A command-line based library management system that allows librarians to manage books, register members, and handle book borrowing/returning operations.

## Features

- Add books to library inventory with multiple copy support
- Register library members with unique IDs
- Borrow and return books with validation
- Check book availability
- Display member borrowing history
- View library statistics

## Project Structure

```
.
├── cmd/
│   └── runner/          # Command file parser and executor
├── domain/              # Domain models and business entities
│   ├── book.go         # Book entity with business rules
│   ├── member.go       # Member entity with borrowing logic
│   └── errors.go       # Domain-specific errors
├── repository/          # Data access layer
│   ├── repository.go   # Repository interfaces
│   └── memory_repository.go  # In-memory implementations
├── service/             # Business logic layer
│   ├── library_service.go     # Core library operations
│   └── library_service_test.go # Unit tests
├── tests/
│   └── testdata/       # Sample command files
├── main.go             # Application entry point
└── go.mod              # Go module definition
```

## Requirements

- Go 1.21 or higher

## Building the Project

```bash
go build -o library-management-system
```

## Running the Application

The application accepts a command file as input:

```bash
./library-management-system <command_file>
```

**Example with the provided sample data:**
```bash
./library-management-system tests/testdata/sample_commands.txt
```

**Or try the example file in the root directory:**
```bash
./library-management-system example_commands.txt
```

**Important:** The command file must contain library commands (like `add_book`, `register_member`, etc.), not Go source code. See the "Supported Commands" section below for the command format.

## Running Tests

Execute all unit tests:

```bash
go test ./...
```

Run tests with verbose output:

```bash
go test ./... -v
```

Run tests with coverage:

```bash
go test ./... -cover
```

## Supported Commands

The system supports the following commands in the input file:

- `add_book {title} {author} {copies}` - Add book(s) to library
- `register_member {member_name}` - Register a new member
- `borrow_book {member_id} {book_id}` - Member borrows a book
- `return_book {member_id} {book_id}` - Member returns a book
- `check_availability {book_id}` - Check available copies of a book
- `display_member_books {member_id}` - Show books borrowed by member
- `display_library_status` - Show overall library statistics

## Sample Input

```
add_book "The Great Gatsby" "F. Scott Fitzgerald" 2
add_book "1984" "George Orwell" 1
register_member "Alice Johnson"
register_member "Bob Smith"
borrow_book 1 1
borrow_book 2 1
borrow_book 1 2
check_availability 1
display_member_books 1
return_book 1 1
display_library_status
```

## Business Rules

1. Book IDs and Member IDs are auto-generated incremental integers starting from 1
2. Maximum borrowing limit per member is 3 books
3. Books can have multiple copies tracked independently
4. Validation rules:
   - Cannot borrow non-existent books or with invalid member IDs
   - Cannot borrow when no copies are available
   - Cannot exceed member borrowing limit
   - Cannot return books that weren't borrowed by that member
5. Book matching is done by book ID, not title

## Design Decisions

### Architecture
- **Layered Architecture**: Separation of concerns with domain, repository, service, and command layers
- **Domain-Driven Design**: Rich domain models with encapsulated business logic
- **Dependency Injection**: Services receive dependencies through constructors for testability

### Domain Layer
- Book and Member entities contain their own business rules
- Immutable IDs to prevent accidental changes
- Clear validation and error messages

### Repository Pattern
- Interface-based repositories for data access abstraction
- In-memory implementation for simplicity (no external dependencies)
- Easy to extend with database implementations if needed

### Service Layer
- LibraryService orchestrates business operations
- Validates business rules before delegating to repositories
- Returns descriptive error messages for user feedback

### Testing
- Comprehensive unit tests for service layer
- Table-driven tests for multiple scenarios
- Test coverage for all business rules and edge cases

## Error Handling

The system provides clear error messages for:
- Invalid book or member IDs
- Unavailable books
- Borrowing limit exceeded
- Invalid return operations

## Development Notes

- No persistence layer required (in-memory storage only)
- No UI, HTTP server, or command-line interface required
- Focus on domain modeling and business logic
- Built with Go standard library (no external dependencies)
