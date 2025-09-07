package db

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

type DB struct {
	addr string
}

func NewDBConnection(addr string) *DB {
	return &DB{addr: addr}
}

func (this *DB) initDB() (*sql.DB, error) {
	db, err := sql.Open("sqlite", this.addr)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func (this *DB) SetupDB() *sql.DB {
	db, err := this.initDB()
	if err != nil {
		log.Fatalf("Error connecting database: %v", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatalf("Error pinging database: %v", err)
	}

	log.Println("Database connected successfully")
	return db
}
