package main

import (
	"encoding/json"
	"os"

	"github.com/CynthiaMugo/BookManager/books"
)

const dataFile = "books.json"

// LoadBooks loads book data from JSON file
func LoadBooks() []books.Book {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		return []books.Book{}
	}

	var list []books.Book
	json.Unmarshal(file, &list)
	return list
}

// SaveBooks saves the books slice to JSON file
func SaveBooks(list []books.Book) {
	data, _ := json.MarshalIndent(list, "", "  ")
	os.WriteFile(dataFile, data, 0644)
}
