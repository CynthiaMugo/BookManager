package main

import (
	"encoding/json"
	"fmt"
	"os"
)

// File where we save the books
const dataFile = "books.json"

// LoadBooks loads book data from JSON file
func LoadBooks() []Book {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		// If file doesn't exist, return empty list
		return []Book{}
	}

	var books []Book
	err = json.Unmarshal(file, &books)
	if err != nil {
		fmt.Println("Error reading JSON:", err)
		return []Book{}
	}

	return books
}

// SaveBooks saves the books slice to JSON file
func SaveBooks(books []Book) {
	data, err := json.MarshalIndent(books, "", "  ")
	if err != nil {
		fmt.Println("Error encoding JSON:", err)
		return
	}

	err = os.WriteFile(dataFile, data, 0644)
	if err != nil {
		fmt.Println("Error writing file:", err)
	}
}
