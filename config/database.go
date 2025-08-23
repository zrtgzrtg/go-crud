package config

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func ConnectDB() {
	var err error
	dsn := os.Getenv("DB_STRING")
	DB, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Could not connect", err)
	}
	fmt.Println("DB connected")

}
