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
