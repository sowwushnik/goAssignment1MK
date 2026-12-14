package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/sowwushnik/assignment1/bank"
	"github.com/sowwushnik/assignment1/company"
	"github.com/sowwushnik/assignment1/library"
	"github.com/sowwushnik/assignment1/shapes"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	lib := library.NewLibrary()
	acc := bank.NewBankAccount("253653", "Student User")

	for {
		fmt.Println("\nMain Menu")
		fmt.Println("1. Library  2. Shapes  3. Company  4. Bank  0. Exit")
		fmt.Print("> ")

		if !scanner.Scan() {
			break
		}
		choice := strings.TrimSpace(scanner.Text())

		switch choice {
		case "1":
			library.RunMenu(lib)
		case "2":
			shapes.PrintShapesDemo()
		case "3":
			company.RunDemo()
		case "4":
			bank.RunMenu(acc)
		case "0":
			fmt.Println("Exiting...")
			return
		default:
			fmt.Println("Invalid option, please try again.")
		}
	}
}
