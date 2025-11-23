
package main

import (
	"log"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var db *gorm.DB

func initDatabase() {
	var err error

	db, err = gorm.Open(sqlite.Open("shop.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	// Auto migrate all models
	db.AutoMigrate(
		&User{},
		&Item{},
		&Cart{},
		&CartItem{},
		&Order{},
	)

	log.Println("Database connected and migrated")
}
