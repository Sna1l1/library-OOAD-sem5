package main

import (
	"fmt"
	"main/handlers"
	"main/models"

	"github.com/gin-gonic/gin"
)

func main() {
	// Connect to database
	models.InitDB()

	r := gin.Default()

	// Routes
	r.GET("/", handlers.DashboardHandler)
	r.GET("/books", handlers.BooksHandler)
	r.GET("/books/new", handlers.NewBookHandler)
	r.POST("/books", handlers.CreateBookHandler)
	r.GET("/books/:id/edit", handlers.EditBookHandler)
	r.POST("/books/:id", handlers.UpdateBookHandler)
	r.POST("/books/:id/delete", handlers.DeleteBookHandler)
	r.GET("/export/csv", handlers.ExportCSVHandler)
	r.POST("/import/csv", handlers.ImportCSVHandler)

	// Management routes
	r.GET("/manage", handlers.ManageHandler)
	r.POST("/authors", handlers.CreateAuthorHandler)
	r.POST("/genres", handlers.CreateGenreHandler)
	r.POST("/publishers", handlers.CreatePublisherHandler)
	r.POST("/categories", handlers.CreateCategoryHandler)
	r.POST("/topics", handlers.CreateTopicHandler)

	fmt.Println("Server starting on http://localhost:8080")
	r.Run(":8080")
}
