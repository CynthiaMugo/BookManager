package books

import "fmt"

// Book struct
type Book struct {
    ID     int
    Title  string
    Author string
    Year   int
}

// Slice to hold all books
var Library []Book

// Add a book
func AddBook(b Book) {
    Library = append(Library, b)
    fmt.Println("Book added:", b.Title)
}

// List all books
func ListBooks() {
    fmt.Println("Library contains:")
    for _, b := range Library {
        fmt.Printf("ID: %d | %s by %s (%d)\n", b.ID, b.Title, b.Author, b.Year)
    }
}

// Delete a book by ID
func DeleteBook(id int) {
    for i, b := range Library {
        if b.ID == id {
            Library = append(Library[:i], Library[i+1:]...)
            fmt.Println("Deleted book:", b.Title)
            return
        }
    }
    fmt.Println("Book not found with ID:", id)
}
