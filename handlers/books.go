package handlers

import (
	"encoding/csv"
	"main/models"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// BooksHandler shows the library with search and filters
func BooksHandler(c *gin.Context) {
	var books []models.Book

	// Get query params for filtering
	search := c.Query("search")
	status := c.Query("status")
	genreID := c.Query("genre")

	query := models.DB.Preload("Authors").Preload("Publisher").Preload("Genres").Preload("Category")

	// Apply filters
	if search != "" {
		query = query.Where("title LIKE ?", "%"+search+"%")
	}
	if status != "" {
		query = query.Where("status = ?", status)
	}
	if genreID != "" {
		query = query.Where("id IN (SELECT book_id FROM book_genres WHERE genre_id = ?)", genreID)
	}

	query.Order("created_at DESC").Find(&books)

	// Get genres for the filter dropdown
	var genres []models.Genre
	models.DB.Find(&genres)

	// Get all categories for displaying shelves
	var categories []models.Category
	models.DB.Find(&categories)

	// Group books by category
	booksByCategory := make(map[uint][]models.Book)
	var uncategorizedBooks []models.Book

	for _, book := range books {
		if book.CategoryID != nil {
			booksByCategory[*book.CategoryID] = append(booksByCategory[*book.CategoryID], book)
		} else {
			uncategorizedBooks = append(uncategorizedBooks, book)
		}
	}

	RenderTemplate(c, "books.html", gin.H{
		"Title":              "My Library",
		"Books":              books,
		"Genres":             genres,
		"Categories":         categories,
		"BooksByCategory":    booksByCategory,
		"UncategorizedBooks": uncategorizedBooks,
		"CurrentSearch":      search,
		"CurrentStatus":      status,
		"CurrentGenre":       genreID,
	})
}

// NewBookHandler shows the form to add a new book
func NewBookHandler(c *gin.Context) {
	var authors []models.Author
	var publishers []models.Publisher
	var genres []models.Genre
	var topics []models.Topic
	var categories []models.Category
	var series []models.Series

	models.DB.Find(&authors)
	models.DB.Find(&publishers)
	models.DB.Find(&genres)
	models.DB.Find(&topics)
	models.DB.Find(&categories)
	models.DB.Find(&series)

	RenderTemplate(c, "book_form.html", gin.H{
		"Title":      "Add New Book",
		"Book":       models.Book{},
		"Authors":    authors,
		"Publishers": publishers,
		"Genres":     genres,
		"Topics":     topics,
		"Categories": categories,
		"Series":     series,
		"IsEdit":     false,
	})
}

// CreateBookHandler saves a new book to the database
func CreateBookHandler(c *gin.Context) {
	book := models.Book{
		Title:  c.PostForm("title"),
		ISBN:   c.PostForm("isbn"),
		Status: c.PostForm("status"),
		Notes:  c.PostForm("notes"),
	}

	if year, err := strconv.Atoi(c.PostForm("publication_year")); err == nil {
		book.PublicationYear = year
	}
	if pages, err := strconv.Atoi(c.PostForm("page_count")); err == nil {
		book.PageCount = pages
	}

	// Parse foreign keys
	if pubID, err := strconv.Atoi(c.PostForm("publisher_id")); err == nil && pubID > 0 {
		book.PublisherID = uint(pubID)
	} else {
		//If no publisher selected, we shouldn't create the book.
		// Since UI will block this, we assume valid input or DB error.
	}
	if seriesID, err := strconv.Atoi(c.PostForm("series_id")); err == nil && seriesID > 0 {
		id := uint(seriesID)
		book.SeriesID = &id
	}
	if catID, err := strconv.Atoi(c.PostForm("category_id")); err == nil && catID > 0 {
		id := uint(catID)
		book.CategoryID = &id
	}

	if err := models.DB.Create(&book).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error creating book (did you select a publisher?): %v", err)
		return
	}

	// Handle many-to-many: Authors
	authorIDs := c.PostFormArray("author_ids")
	if len(authorIDs) > 0 {
		var authors []models.Author
		models.DB.Where("id IN ?", authorIDs).Find(&authors)
		models.DB.Model(&book).Association("Authors").Replace(authors)
	}

	// Handle many-to-many: Genres
	genreIDs := c.PostFormArray("genre_ids")
	if len(genreIDs) > 0 {
		var genres []models.Genre
		models.DB.Where("id IN ?", genreIDs).Find(&genres)
		models.DB.Model(&book).Association("Genres").Replace(genres)
	}

	// Handle many-to-many: Topics
	topicIDs := c.PostFormArray("topic_ids")
	if len(topicIDs) > 0 {
		var topics []models.Topic
		models.DB.Where("id IN ?", topicIDs).Find(&topics)
		models.DB.Model(&book).Association("Topics").Replace(topics)
	}

	c.Redirect(http.StatusFound, "/books")
}

// EditBookHandler shows the form to edit an existing book
func EditBookHandler(c *gin.Context) {
	id := c.Param("id")
	var book models.Book

	result := models.DB.Preload("Authors").Preload("Genres").Preload("Topics").Preload("Publisher").First(&book, id)
	if result.Error != nil {
		c.Redirect(http.StatusFound, "/books")
		return
	}

	var authors []models.Author
	var publishers []models.Publisher
	var genres []models.Genre
	var topics []models.Topic
	var categories []models.Category
	var series []models.Series

	models.DB.Find(&authors)
	models.DB.Find(&publishers)
	models.DB.Find(&genres)
	models.DB.Find(&topics)
	models.DB.Find(&categories)
	models.DB.Find(&series)

	RenderTemplate(c, "book_form.html", gin.H{
		"Title":      "Edit Book",
		"Book":       book,
		"Authors":    authors,
		"Publishers": publishers,
		"Genres":     genres,
		"Topics":     topics,
		"Categories": categories,
		"Series":     series,
		"IsEdit":     true,
	})
}

// UpdateBookHandler updates an existing book
func UpdateBookHandler(c *gin.Context) {
	id := c.Param("id")
	var book models.Book

	if models.DB.First(&book, id).Error != nil {
		c.Redirect(http.StatusFound, "/books")
		return
	}

	book.Title = c.PostForm("title")
	book.ISBN = c.PostForm("isbn")
	book.Status = c.PostForm("status")
	book.Notes = c.PostForm("notes")

	if year, err := strconv.Atoi(c.PostForm("publication_year")); err == nil {
		book.PublicationYear = year
	}
	if pages, err := strconv.Atoi(c.PostForm("page_count")); err == nil {
		book.PageCount = pages
	}

	if pubID, err := strconv.Atoi(c.PostForm("publisher_id")); err == nil && pubID > 0 {
		book.PublisherID = uint(pubID)
	}

	if seriesID, err := strconv.Atoi(c.PostForm("series_id")); err == nil && seriesID > 0 {
		id := uint(seriesID)
		book.SeriesID = &id
	} else {
		book.SeriesID = nil
	}
	if catID, err := strconv.Atoi(c.PostForm("category_id")); err == nil && catID > 0 {
		id := uint(catID)
		book.CategoryID = &id
	} else {
		book.CategoryID = nil
	}

	if err := models.DB.Save(&book).Error; err != nil {
		c.String(http.StatusInternalServerError, "Error updating book: %v", err)
		return
	}

	// Update authors
	authorIDs := c.PostFormArray("author_ids")
	var authors []models.Author
	if len(authorIDs) > 0 {
		models.DB.Where("id IN ?", authorIDs).Find(&authors)
	}
	models.DB.Model(&book).Association("Authors").Replace(authors)

	// Update genres
	genreIDs := c.PostFormArray("genre_ids")
	var genres []models.Genre
	if len(genreIDs) > 0 {
		models.DB.Where("id IN ?", genreIDs).Find(&genres)
	}
	models.DB.Model(&book).Association("Genres").Replace(genres)

	// Update topics
	topicIDs := c.PostFormArray("topic_ids")
	var topics []models.Topic
	if len(topicIDs) > 0 {
		models.DB.Where("id IN ?", topicIDs).Find(&topics)
	}
	models.DB.Model(&book).Association("Topics").Replace(topics)

	c.Redirect(http.StatusFound, "/books")
}

// DeleteBookHandler removes a book from the library
func DeleteBookHandler(c *gin.Context) {
	id := c.Param("id")
	var book models.Book

	if models.DB.First(&book, id).Error == nil {
		models.DB.Model(&book).Association("Authors").Clear()
		models.DB.Model(&book).Association("Genres").Clear()
		models.DB.Model(&book).Association("Topics").Clear()
		models.DB.Delete(&book)
	}

	c.Redirect(http.StatusFound, "/books")
}

// ExportCSVHandler exports the library as a CSV file
func ExportCSVHandler(c *gin.Context) {
	var books []models.Book
	models.DB.Preload("Authors").Preload("Publisher").Preload("Genres").Find(&books)

	c.Header("Content-Type", "text/csv")
	c.Header("Content-Disposition", "attachment;filename=library.csv")

	writer := csv.NewWriter(c.Writer)

	writer.Write([]string{"Title", "Authors", "ISBN", "Year", "Pages", "Status", "Publisher", "Genres", "Notes"})

	for _, book := range books {
		authorNames := ""
		for i, a := range book.Authors {
			if i > 0 {
				authorNames += ", "
			}
			authorNames += a.Name
		}

		genreNames := ""
		for i, g := range book.Genres {
			if i > 0 {
				genreNames += ", "
			}
			genreNames += g.Name
		}

		pubName := ""
		if book.Publisher.ID != 0 {
			pubName = book.Publisher.Name
		}

		writer.Write([]string{
			book.Title,
			authorNames,
			book.ISBN,
			strconv.Itoa(book.PublicationYear),
			strconv.Itoa(book.PageCount),
			book.Status,
			pubName,
			genreNames,
			book.Notes,
		})
	}

	writer.Flush()
}
