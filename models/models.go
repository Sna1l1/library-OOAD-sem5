package models

import (
	"log"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

// Reading status options
const (
	StatusUnread    = "Unread"
	StatusReading   = "Reading"
	StatusCompleted = "Completed"
)

// Book is the central model - a book can have multiple authors, genres, topics
type Book struct {
	ID              uint   `gorm:"primaryKey"`
	Title           string `gorm:"not null"`
	ISBN            string `gorm:"size:20"`
	PublicationYear int
	PageCount       int
	Status          string `gorm:"default:'Unread'"` // Unread, Reading, Completed
	Notes           string `gorm:"type:text"`
	CreatedAt       time.Time
	UpdatedAt       time.Time

	// Foreign keys
	PublisherID uint  `gorm:"not null"`
	SeriesID    *uint // * = Nullable
	CategoryID  *uint

	// Relationships
	Publisher Publisher `gorm:"foreignKey:PublisherID"`
	Series    *Series   `gorm:"foreignKey:SeriesID"`
	Category  *Category `gorm:"foreignKey:CategoryID"`

	// Many-to-Many relationships
	Authors []Author `gorm:"many2many:book_authors;constraint:OnDelete:CASCADE"`
	Genres  []Genre  `gorm:"many2many:book_genres;constraint:OnDelete:CASCADE"`
	Topics  []Topic  `gorm:"many2many:book_topics;constraint:OnDelete:CASCADE"`
}

// Author - can write many books, each book can have many authors
type Author struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"not null;unique"`
	Books []Book `gorm:"many2many:book_authors"`

	// Authors can also be linked to series
	Series []Series `gorm:"many2many:series_authors"`
}

// Publisher - each book has exactly one publisher
type Publisher struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"not null;unique"`
	Books []Book `gorm:"foreignKey:PublisherID"`
}

// Series - a book belongs to at most one series
type Series struct {
	ID      uint     `gorm:"primaryKey"`
	Name    string   `gorm:"not null;unique"`
	Books   []Book   `gorm:"foreignKey:SeriesID"`
	Authors []Author `gorm:"many2many:series_authors"`
}

// Genre - many-to-many with books
type Genre struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"not null;unique"`
	Books []Book `gorm:"many2many:book_genres"`
}

// Topic - many-to-many with books
type Topic struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"not null;unique"`
	Books []Book `gorm:"many2many:book_topics"`
}

// Category - each book can belong to one category
type Category struct {
	ID    uint   `gorm:"primaryKey"`
	Name  string `gorm:"not null;unique"`
	Books []Book `gorm:"foreignKey:CategoryID"`
}

func InitDB() {
	var err error
	DB, err = gorm.Open(sqlite.Open("library.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Auto-migrate all our models
	err = DB.AutoMigrate(
		&Author{},
		&Publisher{},
		&Series{},
		&Genre{},
		&Topic{},
		&Category{},
		&Book{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database connected and migrated!")
}
