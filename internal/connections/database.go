package connection

import (
	"database/sql"
	"log"

	_ "github.com/lib/pq"
)

func Database(dbUrl string) *sql.DB {
	db, err := sql.Open("postgres", dbUrl)

	if err != nil {
		log.Fatal("failed to open database", err)
	}

	if err := db.Ping(); err != nil {
		log.Fatal("failed to ping the database", err)
	}

	return db
}
