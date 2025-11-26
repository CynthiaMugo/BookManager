package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/CynthiaMugo/BookManager/books"
)

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Welcome to BookManager CLI")
	fmt.Println("Type a command: add, list, delete, exit")
	fmt.Println("------------------------------------------")

	for {
		fmt.Print("\n> ")
		input, _ := reader.ReadString('\n')
		command := strings.TrimSpace(strings.ToLower(input))

		switch command {
		case "add":
			handleAdd(reader)
		case "list":
			books.ListBooks()
		case "delete":
			handleDelete(reader)
		case "exit":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Unknown command. Try: add, list, delete, exit")
		}
	}
}

func handleAdd(reader *bufio.Reader) {
	fmt.Print("Enter book title: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	fmt.Print("Enter author: ")
	author, _ := reader.ReadString('\n')
	author = strings.TrimSpace(author)

	books.AddBook(title, author)
}

func handleDelete(reader *bufio.Reader) {
	fmt.Print("Enter book title to delete: ")
	title, _ := reader.ReadString('\n')
	title = strings.TrimSpace(title)

	books.DeleteBook(title)
}
