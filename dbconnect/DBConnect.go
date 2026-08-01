package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
)

type DBConfig struct {
	DB *sql.DB
}

var DbConfig DBConfig

func ConnectToDB() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.Addr = "localhost:3306"
	cfg.DBName = "cloud_storage"

	fmt.Println("Connecting to database...")
	dbError := error(nil)

	DbConfig.DB, dbError = sql.Open("mysql", cfg.FormatDSN())
	if dbError != nil {
		log.Fatal("Error connecting to database: ", dbError)
	}
	// defer DbConfig.DB.Close()

	if err := DbConfig.DB.Ping(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("Connected to MySQL!")
}
