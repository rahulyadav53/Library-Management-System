package main

import (
	"fmt"
	"library-management-system/cmd/runner"
	"library-management-system/repository"
	"library-management-system/service"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: library-management-system <command_file>")
		fmt.Println("\nExample:")
		fmt.Println("  ./library-management-system tests/testdata/sample_commands.txt")
		fmt.Println("\nThe command file should contain library commands like:")
		fmt.Println("  add_book \"Title\" \"Author\" 2")
		fmt.Println("  register_member \"Name\"")
		fmt.Println("  borrow_book 1 1")
		os.Exit(1)
	}

	commandFile := os.Args[1]

	// Initialize repositories
	bookRepo := repository.NewInMemoryBookRepository()
	memberRepo := repository.NewInMemoryMemberRepository()

	// Initialize service
	libraryService := service.NewLibraryService(bookRepo, memberRepo)

	// Initialize command runner
	commandRunner := runner.NewCommandRunner(libraryService)

	// Execute commands from file
	if err := commandRunner.ExecuteFile(commandFile); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
