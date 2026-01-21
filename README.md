# simple-go-api
Simple Go API

## Getting Started

### Prerequisites

- Go 1.13+

### Installing

1. Clone the repository
2. Run `go run main.go`

## Usage

### Endpoints

- `GET /`
  - Returns a JSON object with a message
- `GET /books`
  - Returns a JSON array of books
- `GET /books/:id`
  - Returns a JSON object of a book with the given id
- `POST /books`
  - Creates a new book
- `PATCH /books/checkin`
  - Checks in a book
- `PATCH /books/checkout`
  - Checks out a book
- `DELETE /books/:id`
  - Deletes a book 