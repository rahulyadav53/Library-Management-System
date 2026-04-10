package main

import (
	"fmt"
	"library-management-system/cmd/runner"
	"library-management-system/repository"
	"library-management-system/service"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage:")
		fmt.Println("  library-management-system <command_file>         Run commands from file")
		fmt.Println("  library-management-system -c \"<command>\"         Run a single command")
		fmt.Println("\nFile mode example:")
		fmt.Println("  ./library-management-system example_commands.txt")
		fmt.Println("\nCommand mode examples:")
		fmt.Println("  ./library-management-system -c 'add_book \"Title\" \"Author\" 2'")
		fmt.Println("  ./library-management-system -c 'register_member \"John Doe\"'")
		fmt.Println("  ./library-management-system -c 'display_library_status'")
		os.Exit(1)
	}

	// Initialize repositories
	bookRepo := repository.NewInMemoryBookRepository()
	memberRepo := repository.NewInMemoryMemberRepository()

	// Initialize service
	libraryService := service.NewLibraryService(bookRepo, memberRepo)

	// Initialize command runner
	commandRunner := runner.NewCommandRunner(libraryService)

	// Check if running in command mode (-c flag)
	if os.Args[1] == "-c" {
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: -c flag requires a command")
			os.Exit(1)
		}
		// Join all remaining arguments to handle cases where command is split
		command := strings.Join(os.Args[2:], " ")
		output := commandRunner.ExecuteCommand(command)
		fmt.Println(output)
	} else {
		// File mode
		commandFile := os.Args[1]
		if err := commandRunner.ExecuteFile(commandFile); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	}
}
