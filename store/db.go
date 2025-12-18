package store

import (
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
	"github.com/mehmetfdogan/mfdexchange/internal/config"
)

func NewDB(cfg config.Service) (*sql.DB, error) {
	dsn, loaded := cfg.GetOrDefault("DSN", "")
	if !loaded {
		return nil, fmt.Errorf("DSN not set")
	}
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(30 * time.Minute)
	return db, nil
}
