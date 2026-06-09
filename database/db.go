package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/vivekverma328/grocery-store-management-system/config"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func InitDB() {
	var err error

	connStr := fmt.Sprintf(
		"user=%s password=%s dbname=%s host=%s port=%s sslmode=disable",
		config.GetEnv("DB_USER"),
		config.GetEnv("DB_PASSWORD"),
		config.GetEnv("DB_NAME"),
		config.GetEnv("DB_HOST"),
		config.GetEnv("DB_PORT"),
	)

	DB, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal(err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("Cannot connect to DB", err)
	}

	log.Println("Connected to PostgresSQL")
}
