package books

import "fmt"

type Book struct {
	Title  string
	Author string
}

var library []Book

func AddBook(title, author string) {
	library = append(library, Book{Title: title, Author: author})
	fmt.Println("Book added successfully!")
}

func ListBooks() {
	if len(library) == 0 {
		fmt.Println("No books found.")
		return
	}

	fmt.Println("\n Your Library:")
	for _, book := range library {
		fmt.Printf("- %s by %s\n", book.Title, book.Author)
	}
}

func DeleteBook(title string) {
	for i, book := range library {
		if book.Title == title {
			library = append(library[:i], library[i+1:]...)
			fmt.Println("Book deleted")
			return
		}
	}
	fmt.Println("Book not found.")
}
