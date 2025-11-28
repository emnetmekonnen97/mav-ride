package database

import (
	"log"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func InitDB(dsn string) (*sqlx.DB, error) {

	db, err := sqlx.Connect("pgx", dsn)

	if err != nil {
		return nil, err
	}

	log.Println("Successfully connected to database")

	return db, err
}
