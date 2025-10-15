package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

var DB *sql.DB
var err error

func ConnectToDB() {

	err := godotenv.Load()

	if err != nil {
		log.Fatal("Failed to load .evn: ", err)
		return
	}

	connStr := fmt.Sprintf("user=%s password=%s dbname=%s sslmode=%s",
		os.Getenv("DB_USER"), os.Getenv("DB_PASS"), os.Getenv("DB_NAME"), os.Getenv("DB_SSL"))

	DB, err = sql.Open("postgres", connStr)

	if err != nil {
		log.Fatal("Failed to connect to DB: ", err)
		return
	}

	err = DB.Ping()

	if err != nil {
		log.Panic("Error pinging Database: ", err)
		return
	}

	fmt.Println("Connected to database hehehe")
	uploadsDir := os.Getenv("UPLOADS_DIR")
	os.MkdirAll(uploadsDir, os.ModePerm)

}
