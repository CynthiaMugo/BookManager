package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/CynthiaMugo/BookManager/books"
)

func printHelp() {
	fmt.Println(books.Bold, books.Blue, "Available Commands:", books.Reset)
	fmt.Println("  add <Title>, <Author>")
	fmt.Println("  list")
	fmt.Println("  search <keyword>")
	fmt.Println("  update <id>, <New Title>, <New Author>")
	fmt.Println("  delete <id>")
	fmt.Println("  save")
	fmt.Println("  exit")
}

func main() {
	bookList := LoadBooks()
	reader := bufio.NewReader(os.Stdin)

	fmt.Println(books.Bold, books.Green, "Welcome to BookManager CLI!", books.Reset)
	printHelp()

	for {
		fmt.Print("\n> ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch {

		case input == "help":
			printHelp()

		case input == "list":
			books.ListBooks(bookList)

		case strings.HasPrefix(input, "add "):
			parts := strings.SplitN(input[4:], ",", 2)
			if len(parts) != 2 {
				fmt.Println(books.Red, "Format: add Title, Author", books.Reset)
				continue
			}

			title := strings.TrimSpace(parts[0])
			author := strings.TrimSpace(parts[1])

			bookList = books.AddBook(bookList, title, author)
			SaveBooks(bookList)

		case strings.HasPrefix(input, "search "):
			keyword := strings.TrimSpace(input[7:])
			books.SearchBooks(bookList, keyword)

		case strings.HasPrefix(input, "delete "):
			idStr := strings.TrimSpace(input[7:])
			id, err := strconv.Atoi(idStr)
			if err != nil {
				fmt.Println(books.Red, "ID must be a number.", books.Reset)
				continue
			}

			bookList = books.DeleteBook(bookList, id)
			SaveBooks(bookList)

		case strings.HasPrefix(input, "update "):
			parts := strings.SplitN(input[7:], ",", 3)
			if len(parts) != 3 {
				fmt.Println(books.Red, "Format: update <id>, Title, Author", books.Reset)
				continue
			}

			id, err := strconv.Atoi(strings.TrimSpace(parts[0]))
			if err != nil {
				fmt.Println(books.Red, "ID must be a number.", books.Reset)
				continue
			}

			newTitle := strings.TrimSpace(parts[1])
			newAuthor := strings.TrimSpace(parts[2])

			bookList = books.UpdateBook(bookList, id, newTitle, newAuthor)
			SaveBooks(bookList)

		case input == "save":
			SaveBooks(bookList)
			fmt.Println(books.Green, "Books saved.", books.Reset)

		case input == "exit":
			SaveBooks(bookList)
			fmt.Println(books.Green, "Goodbye!", books.Reset)
			return

		default:
			fmt.Println(books.Yellow, "Unknown command. Type 'help'.", books.Reset)
		}
	}
}
