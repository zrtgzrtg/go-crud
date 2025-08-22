package config

import (
	"database/sql"
	"fmt"
	"log"
)

var db *sql.DB

func connectDB() {
	var err error
	dsn := "postgres://username:password@localhost:5432/crud_app"
	db, err = sql.Open("pgx", dsn)
	if err != nil {
		log.Fatalf("Could not connect", err)

		fmt.Println("DB connected")
	}

}
