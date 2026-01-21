package main

import (

	// "log"
	// "errors"
	"errors"
	"net/http"

	// "encoding/json"
	"github.com/gin-gonic/gin"
)

type book struct {
	ID 				string 	`json:"id"`
	Title 		string 	`json:"title"`
	Author 		string 	`json:"author"`
	Quantity	int 		`json:"quantity"`
}

// Sample database
var books = []book{
	{ID: "1", Title: "The Great Gatsby", Author: "F. Scott Fitzgerald", Quantity: 10},
	{ID: "2", Title: "The Catcher in the Rye", Author: "J.D. Salinger", Quantity: 5},
	{ID: "3", Title: "To Kill a Mockingbird", Author: "Harper Lee", Quantity: 8},
	{ID: "4", Title: "1984", Author: "George Orwell", Quantity: 12},
	{ID: "5", Title: "Pride and Prejudice", Author: "Jane Austen", Quantity: 15},
}

func getRoot(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, gin.H{
		"message": "Hello World!",
	})
}

func getBooks(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, books)
}

func getBookById(id string) (*book, error) {
	for i, b := range books {
		if b.ID == id {
			return &books[i], nil
		}
	}

	return nil, errors.New("book not found")
}

func bookById(c *gin.Context) {
	id := c.Param("id")
	book, err := getBookById(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	}

	c.IndentedJSON(http.StatusOK, book)
}

func checkInBook(c *gin.Context){
	id, ok := c.GetQuery("id")

	if !ok {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"message": "missing id parameter",
		})
		return
	}

	book, err := getBookById(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	}

	book.Quantity++
	books = append(books, *book)
	c.IndentedJSON(http.StatusOK, book)
}

func checkoutBook(c *gin.Context){
	id, ok := c.GetQuery("id")

	if !ok {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"message": "missing id parameter",
		})
		return
	}

	book, err := getBookById(id)

	if err != nil {
		c.IndentedJSON(http.StatusNotFound, gin.H{
			"message": err.Error(),
		})
		return
	}

	if book.Quantity == 0 {
		c.IndentedJSON(http.StatusBadRequest, gin.H{
			"message": "book is out of stock",
		})
		return
	}

	book.Quantity--
	books = append(books, *book)
	c.IndentedJSON(http.StatusOK, book)
}

func deleteBook(c *gin.Context) {
	id := c.Param("id")

	for i, b := range books {
		if b.ID == id {
			books = append(books[:i], books[i+1:]...)

			c.IndentedJSON(http.StatusOK, gin.H{
				"message": "book deleted",
			})
			return
		}
	}

	c.IndentedJSON(http.StatusNotFound, gin.H{
		"message": "book not found",
	})
}

func createBook(c *gin.Context) {
	var newBook book

	err := c.BindJSON(&newBook);

	if  err != nil {
		return
	}

	books = append(books, newBook)
	c.IndentedJSON(http.StatusCreated, newBook)
}

func main() {
	router := gin.Default()
	
	router.GET("/", getRoot)

	router.GET("/books", getBooks)

	router.GET("/books/:id", bookById)

	router.POST("/books", createBook)
	
	router.PATCH("/books/checkin", checkInBook)
	
	router.PATCH("/books/checkout", checkoutBook)

	router.DELETE("/books/:id", deleteBook)

	router.Run("localhost:8080")
}