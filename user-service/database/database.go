package database

import (
	"log"
	"service-user/domain"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("database.db"), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	err = db.AutoMigrate(&domain.UserEntity{})
	if err != nil {
		log.Fatalf("failed to migrate database: %v", err)
	}
	return db
}
