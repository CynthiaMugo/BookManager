package utils

import "fmt"

// Print a separator line
func PrintSeparator() {
    fmt.Println("---------------------------")
}

// Welcome message
func Welcome() {
    fmt.Println("Welcome to the Book Manager CLI!")
    PrintSeparator()
}