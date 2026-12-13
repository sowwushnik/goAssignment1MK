package library

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func RunMenu(lib *Library) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("\nLibrary")
		fmt.Println("1. Add book 2. Borrow 3. Return 4. List available 0. Back")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			fmt.Print("Title: ")
			scanner.Scan()
			title := strings.TrimSpace(scanner.Text())

			fmt.Print("Author: ")
			scanner.Scan()
			author := strings.TrimSpace(scanner.Text())

			err := lib.AddBook(Book{
				ID:     id,
				Title:  title,
				Author: author,
			})
			if err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book added.")
			}

		case "2":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := lib.BorrowBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book borrowed.")
			}

		case "3":
			fmt.Print("ID: ")
			scanner.Scan()
			id := strings.TrimSpace(scanner.Text())

			if err := lib.ReturnBook(id); err != nil {
				fmt.Printf("Error: %v\n", err)
			} else {
				fmt.Println("Book returned.")
			}

		case "4":
			books := lib.ListAvailableBooks()
			if len(books) == 0 {
				fmt.Println("No available books.")
				continue
			}
			for _, b := range books {
				fmt.Printf("- [%s] %s by %s\n", b.ID, b.Title, b.Author)
			}

		case "0":
			return

		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
