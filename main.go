package main

import (
    "bufio"
    "fmt"
    "os"
    "strings"
)

type Book struct {
    ID     int    `json:"id"`
    Title  string `json:"title"`
    Author string `json:"author"`
}

func printHelp() {
    fmt.Println("Available Commands:")
    fmt.Println("  add <Title>, <Author>   - Add a new book")
    fmt.Println("  list                    - List all books")
    fmt.Println("  exit                    - Save and quit")
    fmt.Println("  help                    - Show this help menu")
}

func main() {
    books := LoadBooks()
    reader := bufio.NewReader(os.Stdin)

    fmt.Println("Welcome to BookManager CLI with Save/Load)")
    fmt.Println("Type 'help' to see available commands.")
    printHelp()

    for {
        fmt.Print("\n> ")
        input, _ := reader.ReadString('\n')
        input = strings.TrimSpace(input)

        switch {

        case input == "help":
            printHelp()

        case input == "exit":
            fmt.Println("Saving before exit...")
            SaveBooks(books)
            fmt.Println("Goodbye!")
            return

        case input == "list":
            if len(books) == 0 {
                fmt.Println("No books found.")
            } else {
                fmt.Println("Your Books:")
                for _, b := range books {
                    fmt.Printf("  [%d] %s — %s\n", b.ID, b.Title, b.Author)
                }
            }

        case strings.HasPrefix(input, "add "):
            parts := strings.SplitN(input[4:], ",", 2)
            if len(parts) != 2 {
                fmt.Println("Wrong format!")
                fmt.Println("Use: add Title, Author")
                continue
            }

            newBook := Book{
                ID:     len(books) + 1,
                Title:  strings.TrimSpace(parts[0]),
                Author: strings.TrimSpace(parts[1]),
            }

            books = append(books, newBook)
            SaveBooks(books)
            fmt.Printf("Book added: \"%s\" by %s\n", newBook.Title, newBook.Author)

        default:
            fmt.Println("Unknown command. Type 'help' to see options.")
        }
    }
}
