package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

var DB *sql.DB

func Connect() {
	var err error
	if err := godotenv.Load(); err != nil {
        log.Fatal("Error loading .env file")
    }
	dns := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)
	// fmt.Print(dns)
	DB, err = sql.Open("mysql", dns)
	if err != nil {
		fmt.Println(dns,"dns")
		log.Fatal("Failed to connect to DB:", err)
	}
	if err = DB.Ping(); err != nil {
		fmt.Println(dns,"dns")
		log.Fatal("DB unreachable:", err)
	}
	// log.Println("Connected to database ✅")
}
