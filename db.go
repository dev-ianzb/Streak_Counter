// db.go
package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func NewDB() *sql.DB {
	connStr := "host=localhost port=5432 user=postgres password=postgres dbname=crud_demo sslmode=disable"

	db, err := sql.Open("pgx", connStr)
	if err != nil {
		log.Fatal(err)
	}

	// Important: sql.Open doesn't actually connect, it just validates args.
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// Pool tuning — matters once you have concurrent goroutines hitting it
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)

	fmt.Println("connected to database")
	return db
}
