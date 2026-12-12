package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"github.com/go-sql-driver/mysql"
)

type DBConfig struct {
	DB *sql.DB
}

var DbConfig DBConfig

func ConnectToDB() {
	cfg := mysql.NewConfig()
	cfg.User = os.Getenv("DBUSER")
	cfg.Passwd = os.Getenv("DBPASS")
	cfg.Net = "tcp"
	cfg.Addr = os.Getenv("DB_ADDR")
	if cfg.Addr == "" {
		cfg.Addr = "localhost:3306"
	}
	cfg.DBName = os.Getenv("DB_NAME")
	if cfg.DBName == "" {
		cfg.DBName = "cloud_storage"
	}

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
