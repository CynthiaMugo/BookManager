package books

import (
	"fmt"
	"strings"
)

const (
	Reset  = "\033[0m"
	Green  = "\033[32m"
	Red    = "\033[31m"
	Blue   = "\033[34m"
	Yellow = "\033[33m"
	Bold   = "\033[1m"
)

type Book struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Author string `json:"author"`
}

func AddBook(list []Book, title, author string) []Book {
	newBook := Book{
		ID:     len(list) + 1,
		Title:  title,
		Author: author,
	}

	list = append(list, newBook)
	fmt.Println(Green, "Book added successfully!", Reset)
	return list
}

func ListBooks(list []Book) {
	if len(list) == 0 {
		fmt.Println(Yellow, "No books found.", Reset)
		return
	}

	fmt.Println(Blue, "\nYour Library:", Reset)
	for _, book := range list {
		fmt.Printf("  [%d] %s — %s\n", book.ID, book.Title, book.Author)
	}
}

func SearchBooks(list []Book, keyword string) {
	keyword = strings.ToLower(keyword)
	found := false

	fmt.Println(Blue, "Search results:", Reset)
	for _, book := range list {
		if strings.Contains(strings.ToLower(book.Title), keyword) ||
			strings.Contains(strings.ToLower(book.Author), keyword) {
			fmt.Printf("  [%d] %s — %s\n", book.ID, book.Title, book.Author)
			found = true
		}
	}

	if !found {
		fmt.Println(Yellow, "No matching books found.", Reset)
	}
}

func UpdateBook(list []Book, id int, newTitle, newAuthor string) []Book {
	for i, book := range list {
		if book.ID == id {
			list[i].Title = newTitle
			list[i].Author = newAuthor
			fmt.Println(Green, "Book updated successfully!", Reset)
			return list
		}
	}

	fmt.Println(Red, "Book ID not found.", Reset)
	return list
}

func DeleteBook(list []Book, id int) []Book {
	for i, book := range list {
		if book.ID == id {
			list = append(list[:i], list[i+1:]...)
			fmt.Println(Green, "Book deleted.", Reset)
			return list
		}
	}

	fmt.Println(Red, "Book ID not found.", Reset)
	return list
}
