package config

import (
	"log"

	"discount-engine/models"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB


func InitDB() {
	dsn := "root:razeem19@tcp(127.0.0.1:3306)/engine"

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}


	err = DB.AutoMigrate(
		&models.Rule{},
		&models.AppliedDiscount{},
	)
	if err != nil {
		log.Printf("failed to auto-migrate database: %v", err)
		return
	}

	log.Println("Database connection and migration successful")
}
