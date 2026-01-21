package main

import (
	"errors"
	"net/http"
	"sync"

	"github.com/gin-gonic/gin"
)

type book struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Quantity int    `json:"quantity"`
}

var books = []book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 10},
	{ID: "2", Title: "The Catcher in the Rye", Author: "J.D. Salinger", Quantity: 5},
	{ID: "3", Title: "To Kill a Mockingbird", Author: "Harper Lee", Quantity: 8},
}

var mu sync.Mutex

func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books)
}

func getBookByIdHelper(id string) (*book, error) {
	for i, b := range books {
		if b.ID == id {
			return &books[i], nil
		}
	}
	return nil, errors.New("book not found")
}

func bookById(c *gin.Context) {
	id := c.Param("id")
	
	// Lock reading
	mu.Lock()
	defer mu.Unlock()

	book, err := getBookByIdHelper(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func checkoutBook(c *gin.Context) {
	id := c.Param("id")

	// Lock writing
	mu.Lock()
	defer mu.Unlock()

	book, err := getBookByIdHelper(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
		return
	}

	if book.Quantity <= 0 {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "book is out of stock"})
		return
	}

	book.Quantity--
	
	c.IndentedJSON(http.StatusOK, book)
}

func checkInBook(c *gin.Context) {
	id := c.Param("id")

	mu.Lock()
	defer mu.Unlock()

	book, err := getBookByIdHelper(id)
	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
		return
	}

	book.Quantity++

	c.IndentedJSON(http.StatusOK, book)
}

func deleteBook(c *gin.Context) {
	id := c.Param("id")

	mu.Lock()
	defer mu.Unlock()

	for i, b := range books {
		if b.ID == id {
			// Delete from slice
			books = append(books[:i], books[i+1:]...)
			c.IndentedJSON(http.StatusOK, gin.H{"message": "book deleted"})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "book not found"})
}

func createBook(c *gin.Context) {
	var newBook book

	if err := c.BindJSON(&newBook); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"message": "Invalid request body"})
		return
	}

	mu.Lock()
	defer mu.Unlock()
	
	books = append(books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func main() {
	router := gin.Default()

	router.GET("/books", getBooks)
	router.GET("/books/:id", bookById)

	router.POST("/books", createBook)
	
	router.PATCH("/books/:id/checkout", checkoutBook)
	router.PATCH("/books/:id/checkin", checkInBook)
	
	router.DELETE("/books/:id", deleteBook)

	router.Run("localhost:8080")
}