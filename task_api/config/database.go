package config

import (
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB
var urlDSN = "host=localhost user=postgres password=573636 dbname=godatabase port=5432 sslmode=disable"

func ConnectDB() {

	db, err := gorm.Open(postgres.Open(urlDSN), &gorm.Config{})

	if err != nil {
		panic("Databse connection failed")
	}
	DB = db

}
