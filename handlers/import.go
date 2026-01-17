package handlers

import (
	"encoding/csv"
	"log"
	"main/models"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// Expected CSV header (must match export format exactly)
var expectedHeader = []string{"Title", "Authors", "ISBN", "Year", "Pages", "Status", "Publisher", "Genres", "Notes"}

// ImportCSVHandler imports books from an uploaded CSV file
func ImportCSVHandler(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.String(http.StatusBadRequest, "No file uploaded: %v", err)
		return
	}

	if !strings.HasSuffix(strings.ToLower(file.Filename), ".csv") {
		c.String(http.StatusBadRequest, "Only CSV files are accepted")
		return
	}

	f, err := file.Open()
	if err != nil {
		c.String(http.StatusInternalServerError, "Could not open file: %v", err)
		return
	}
	defer f.Close()

	//Parse csv
	reader := csv.NewReader(f)
	records, err := reader.ReadAll()
	if err != nil {
		c.String(http.StatusBadRequest, "Could not parse CSV: %v", err)
		return
	}

	if len(records) < 1 {
		c.String(http.StatusBadRequest, "CSV file is empty")
		return
	}

	//Validate rows
	header := records[0]
	if !validateHeader(header) {
		c.String(http.StatusBadRequest, "Invalid CSV format. Expected header: %v", expectedHeader)
		return
	}

	// Process each data row
	importedCount := 0
	skippedCount := 0

	for i, row := range records[1:] {
		if len(row) < 9 {
			skippedCount++
			continue // Skip malformed rows
		}

		title := strings.TrimSpace(row[0])
		authorsStr := strings.TrimSpace(row[1])
		isbn := strings.TrimSpace(row[2])
		yearStr := strings.TrimSpace(row[3])
		pagesStr := strings.TrimSpace(row[4])
		status := strings.TrimSpace(row[5])
		publisherName := strings.TrimSpace(row[6])
		genresStr := strings.TrimSpace(row[7])
		notes := strings.TrimSpace(row[8])

		if title == "" {
			skippedCount++
			continue
		}

		if publisherName == "" {
			skippedCount++
			continue
		}

		// Find or create Publisher
		var publisher models.Publisher
		models.DB.FirstOrCreate(&publisher, models.Publisher{Name: publisherName})

		year, _ := strconv.Atoi(yearStr)
		pages, _ := strconv.Atoi(pagesStr)

		// Validate status
		if status != models.StatusUnread && status != models.StatusReading && status != models.StatusCompleted {
			status = models.StatusUnread
		}

		book := models.Book{
			Title:           title,
			ISBN:            isbn,
			PublicationYear: year,
			PageCount:       pages,
			Status:          status,
			Notes:           notes,
			PublisherID:     publisher.ID,
		}

		if err := models.DB.Create(&book).Error; err != nil {
			log.Println(err)
			skippedCount++
			_ = i // unused variable warning
			continue
		}

		// Find or create Authors
		if authorsStr != "" {
			authorNames := strings.Split(authorsStr, ",")
			var authors []models.Author
			for _, name := range authorNames {
				name = strings.TrimSpace(name)
				if name != "" {
					var author models.Author
					models.DB.FirstOrCreate(&author, models.Author{Name: name})
					authors = append(authors, author)
				}
			}
			if len(authors) > 0 {
				models.DB.Model(&book).Association("Authors").Replace(authors)
			}
		}

		// Find or create Genres
		if genresStr != "" {
			genreNames := strings.Split(genresStr, ",")
			var genres []models.Genre
			for _, name := range genreNames {
				name = strings.TrimSpace(name)
				if name != "" {
					var genre models.Genre
					models.DB.FirstOrCreate(&genre, models.Genre{Name: name})
					genres = append(genres, genre)
				}
			}
			if len(genres) > 0 {
				models.DB.Model(&book).Association("Genres").Replace(genres)
			}
		}

		importedCount++
	}

	// Redirect back to books
	c.Redirect(http.StatusFound, "/books")
}

// check if the CSV rows matches expected format
func validateHeader(header []string) bool {
	if len(header) != len(expectedHeader) {
		return false
	}
	for i, col := range header {
		if strings.TrimSpace(col) != expectedHeader[i] {
			return false
		}
	}
	return true
}
