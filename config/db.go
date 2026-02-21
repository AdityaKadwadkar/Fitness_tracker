package config

import (
	"fmt"
	"log"
	"os"

	"github.com/glebarez/sqlite"
	"github.com/kadwa/fitness-tracker-api/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dsn := os.Getenv("DATABASE_URL")

	if dsn != "" {
		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err != nil {
			log.Printf("Failed to connect to PostgreSQL: %v. Falling back to SQLite.", err)
			dsn = "" // Trigger SQLite fallback
		}
	}

	if dsn == "" {
		log.Println("Using SQLite database (fitness_tracker.db)")
		DB, err = gorm.Open(sqlite.Open("fitness_tracker.db?_pragma=foreign_keys(1)"), &gorm.Config{})
		if err != nil {
			log.Fatal("Failed to connect to SQLite database:", err)
		}
	}

	fmt.Println("Database connection established")

	// Auto-migrate models
	err = DB.AutoMigrate(
		&models.User{},
		&models.Workout{},
		&models.Streak{},
		&models.Achievement{},
	)
	if err != nil {
		log.Fatal("Failed to migrate database:", err)
	}

	log.Println("Database migration completed")
}
