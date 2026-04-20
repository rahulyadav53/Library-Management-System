package runner

import (
	"bufio"
	"fmt"
	"library-management-system/service"
	"os"
	"strconv"
	"strings"
)

// CommandRunner executes commands from a file
type CommandRunner struct {
	service *service.LibraryService
}

// NewCommandRunner creates a new command runner
func NewCommandRunner(service *service.LibraryService) *CommandRunner {
	return &CommandRunner{
		service: service,
	}
}

// ExecuteFile reads and executes commands from a file
func (r *CommandRunner) ExecuteFile(filename string) error {
	file, err := os.Open(filename)
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue // Skip empty lines and comments
		}

		output := r.ExecuteCommand(line)
		fmt.Println(output)
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	return nil
}

// ExecuteCommand parses and executes a single command
func (r *CommandRunner) ExecuteCommand(line string) string {
	parts := r.parseCommandLine(line)
	if len(parts) == 0 {
		return "Invalid command"
	}

	command := parts[0]

	switch command {
	case "add_book":
		if len(parts) != 4 {
			return "Invalid add_book command: requires title, author, and copies"
		}
		title := parts[1]
		author := parts[2]
		copies, err := strconv.Atoi(parts[3])
		if err != nil {
			return "Invalid copies value"
		}
		return r.service.AddBook(title, author, copies)

	case "register_member":
		if len(parts) != 2 {
			return "Invalid register_member command: requires member name"
		}
		return r.service.RegisterMember(parts[1])

	case "borrow_book":
		if len(parts) != 3 {
			return "Invalid borrow_book command: requires member_id and book_id"
		}
		memberID, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Invalid member ID"
		}
		bookID, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Invalid book ID"
		}
		isAutoReservation := false // Default to false for command line execution
		return r.service.BorrowBook(memberID, bookID, isAutoReservation)

	case "return_book":
		if len(parts) != 3 {
			return "Invalid return_book command: requires member_id and book_id"
		}
		memberID, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Invalid member ID"
		}
		bookID, err := strconv.Atoi(parts[2])
		if err != nil {
			return "Invalid book ID"
		}
		return r.service.ReturnBook(memberID, bookID)

	case "check_availability":
		if len(parts) != 2 {
			return "Invalid check_availability command: requires book_id"
		}
		bookID, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Invalid book ID"
		}
		return r.service.CheckAvailability(bookID)

	case "display_member_books":
		if len(parts) != 2 {
			return "Invalid display_member_books command: requires member_id"
		}
		memberID, err := strconv.Atoi(parts[1])
		if err != nil {
			return "Invalid member ID"
		}
		return r.service.DisplayMemberBooks(memberID)

	case "display_library_status":
		return r.service.DisplayLibraryStatus()

	default:
		return fmt.Sprintf("Unknown command: %s", command)
	}
}

// parseCommandLine parses a command line handling quoted strings
func (r *CommandRunner) parseCommandLine(line string) []string {
	var parts []string
	var current strings.Builder
	inQuotes := false

	for i := 0; i < len(line); i++ {
		char := line[i]

		if char == '"' {
			inQuotes = !inQuotes
		} else if char == ' ' && !inQuotes {
			if current.Len() > 0 {
				parts = append(parts, current.String())
				current.Reset()
			}
		} else {
			current.WriteByte(char)
		}
	}

	if current.Len() > 0 {
		parts = append(parts, current.String())
	}

	return parts
}
