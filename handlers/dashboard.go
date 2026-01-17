package handlers

import (
	"main/models"

	"github.com/gin-gonic/gin"
)

// DashboardHandler shows the dashboard with library stats
func DashboardHandler(c *gin.Context) {
	var totalBooks int64
	var unreadCount int64
	var readingCount int64
	var completedCount int64

	models.DB.Model(&models.Book{}).Count(&totalBooks)
	models.DB.Model(&models.Book{}).Where("status = ?", models.StatusUnread).Count(&unreadCount)
	models.DB.Model(&models.Book{}).Where("status = ?", models.StatusReading).Count(&readingCount)
	models.DB.Model(&models.Book{}).Where("status = ?", models.StatusCompleted).Count(&completedCount)
	// Recommend one random unread book
	var recommendedBook models.Book
	// ORDER BY RANDOM()
	models.DB.Preload("Authors").Preload("Genres").Where("status = ?", models.StatusUnread).Order("RANDOM()").First(&recommendedBook)

	RenderTemplate(c, "index.html", gin.H{
		"Title":           "Dashboard",
		"TotalBooks":      totalBooks,
		"UnreadCount":     unreadCount,
		"ReadingCount":    readingCount,
		"CompletedCount":  completedCount,
		"RecommendedBook": recommendedBook,
	})
}
