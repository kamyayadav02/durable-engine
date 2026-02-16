package engine

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"sync"
)

type Storage struct {
	DB   *sql.DB
	Lock sync.Mutex
}

func NewStorage(path string) (*Storage, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
	CREATE TABLE IF NOT EXISTS steps (
		workflow_id TEXT,
		step_key TEXT,
		status TEXT,
		output TEXT,
		PRIMARY KEY (workflow_id, step_key)
	);
	`)
	if err != nil {
		return nil, err
	}

	return &Storage{DB: db}, nil
}
