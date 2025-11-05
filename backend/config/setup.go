package config

import (
	"todo/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	dns := "postgres://postgres:admin7@localhost:5432/go_restapi?sslmode=disable&timezone=Asia/Shanghai"
	database, err := gorm.Open(postgres.Open(dns), &gorm.Config{})

	if err != nil {
		panic("Failed to connect to database!")
	}

	database.AutoMigrate(&models.Post{})

	DB = database
}
