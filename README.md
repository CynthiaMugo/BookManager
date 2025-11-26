# BookManager CLI

A simple interactive command-line application built in **Go** for managing a personal library. Users can add, list, search, update, and delete books with persistent storage in JSON. The CLI also features colored output for improved readability.

---

## Features

- **Add books** with title and author
- **List all books** in your library
- **Search** books by title or author
- **Update** book details by ID
- **Delete** books by ID
- **Persistent storage** using a JSON file (`books.json`)
- **Pretty colored terminal output** for better UX
- **Interactive CLI** with prompts and help menu

---

## Getting Started

### Prerequisites

- [Go](https://golang.org/dl/) 1.20+ installed
- Terminal / Command Prompt

### Clone the repository

```bash
git clone git@github.com:CynthiaMugo/BookManager.git
cd BookManager
```
### Running the application

```
go run .
```
You will see a Welcome message and a prompt
```
Welcome to BookManager CLI
Type 'help' to see available commands.
```
## Commands
| Command                         | Description                            |
| ------------------------------- | -------------------------------------- |
| `add <Title>, <Author>`         | Add a new book to the library          |
| `list`                          | List all books                         |
| `search <keyword>`              | Search books by title or author        |
| `update <ID> <Title>, <Author>` | Update a book’s title and author by ID |
| `delete <ID>`                   | Delete a book by ID                    |
| `help`                          | Show available commands                |
| `exit`                          | Save changes and quit                  |

## Example
```
> add Deceptions, Judith Michael
Book added successfully!

> list
  [1] Deceptions — Judith Michael

> search Judith
  [1] Deceptions — Judith Michael

> update 1 Deceptions Revised, Judith Michael
Book updated successfully!

> delete 1
Book deleted.
```

## Project Structure

```
BookManager/
│
├── books/              # Package with core Book logic
│   └── books.go
├── main.go             # CLI entry point
├── data.go             # JSON save/load functionality
└── books.json          # Persisted library data
```

## License

This project is open-source and free to use.

