package handlers

import (
	"main/models"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ManageHandler shows a page to add authors, genres, publishers, etc.
func ManageHandler(c *gin.Context) {
	var authors []models.Author
	var publishers []models.Publisher
	var genres []models.Genre
	var topics []models.Topic
	var categories []models.Category

	models.DB.Find(&authors)
	models.DB.Find(&publishers)
	models.DB.Find(&genres)
	models.DB.Find(&topics)
	models.DB.Find(&categories)

	RenderTemplate(c, "manage.html", gin.H{
		"Title":      "Manage Library Data",
		"Authors":    authors,
		"Publishers": publishers,
		"Genres":     genres,
		"Topics":     topics,
		"Categories": categories,
	})
}

// CreateAuthorHandler adds a new author
func CreateAuthorHandler(c *gin.Context) {
	name := c.PostForm("name")
	if name != "" {
		models.DB.Create(&models.Author{Name: name})
	}
	c.Redirect(http.StatusFound, "/manage")
}

// CreateGenreHandler adds a new genre
func CreateGenreHandler(c *gin.Context) {
	name := c.PostForm("name")
	if name != "" {
		models.DB.Create(&models.Genre{Name: name})
	}
	c.Redirect(http.StatusFound, "/manage")
}

// CreatePublisherHandler adds a new publisher
func CreatePublisherHandler(c *gin.Context) {
	name := c.PostForm("name")
	if name != "" {
		models.DB.Create(&models.Publisher{Name: name})
	}
	c.Redirect(http.StatusFound, "/manage")
}

// CreateCategoryHandler adds a new category
func CreateCategoryHandler(c *gin.Context) {
	name := c.PostForm("name")
	if name != "" {
		models.DB.Create(&models.Category{Name: name})
	}
	c.Redirect(http.StatusFound, "/manage")
}

// CreateTopicHandler adds a new topic
func CreateTopicHandler(c *gin.Context) {
	name := c.PostForm("name")
	if name != "" {
		models.DB.Create(&models.Topic{Name: name})
	}
	c.Redirect(http.StatusFound, "/manage")
}
