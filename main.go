package main

import (
    // "fmt"
    "github.com/CynthiaMugo/BookManager/books"
    "github.com/CynthiaMugo/BookManager/utils"
)

func main() {
    utils.Welcome()

    // Add some books
    books.AddBook(books.Book{ID: 1, Title: "Dune", Author: "Frank Herbert", Year: 1965})
    books.AddBook(books.Book{ID: 2, Title: "1984", Author: "George Orwell", Year: 1949})
    books.AddBook(books.Book{ID: 3, Title: "Mistborn", Author: "Brandon Sanderson", Year: 2006})

    utils.PrintSeparator()
    
    // List all books
    books.ListBooks()

    utils.PrintSeparator()

    // Delete a book
    books.DeleteBook(2)

    utils.PrintSeparator()

    // List books again to see the update
    books.ListBooks()
}
