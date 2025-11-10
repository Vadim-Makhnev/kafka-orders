package db

import (
	"database/sql"
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var DB *sql.DB

func Connect(dataSource string) {
	var err error
	DB, err = sql.Open("pgx", dataSource)
	if err != nil {
		log.Fatal("failed connect to the database:", err)
	}

	err = DB.Ping()
	if err != nil {
		log.Fatal("failed to ping database:", err)
	}

	createTable()
	log.Println("successfully connected to the database")
}

func createTable() {
	query := `
	CREATE TABLE IF NOT EXISTS orders (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		amount DOUBLE PRECISION NOT NULL,
		status TEXT NOT NULL,
		created TIMESTAMP WITH TIME ZONE DEFAULT NOW()
	);`
	_, err := DB.Exec(query)
	if err != nil {
		log.Fatal("table create failed:", err)
	}
}
