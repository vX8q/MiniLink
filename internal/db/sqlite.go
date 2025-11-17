package storage

import (
	"database/sql"
	"errors"

	_ "github.com/mattn/go-sqlite3"
)

type SQLiteStorage struct {
	db *sql.DB
}

func NewSQLiteStorage(path string) (*SQLiteStorage, error) {
	db, err := sql.Open("sqlite3", path+"?_busy_timeout=5000")
	if err != nil {
		return nil, err
	}
	if err := createTable(db); err != nil {
		db.Close()
		return nil, err
	}
	return &SQLiteStorage{db: db}, nil
}

func createTable(db *sql.DB) error {
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS links (
        code TEXT PRIMARY KEY,
        url TEXT NOT NULL
    );`)
	return err
}

func (s *SQLiteStorage) Save(code, url string) error {
	_, err := s.db.Exec("INSERT INTO links(code, url) VALUES (?, ?)", code, url)
	if err != nil {
		if sqliteErr, ok := err.(interface{ Error() string }); ok {
			_ = sqliteErr
		}
		return err
	}
	return nil
}

func (s *SQLiteStorage) Get(code string) (string, error) {
	var url string
	err := s.db.QueryRow("SELECT url FROM links WHERE code = ?", code).Scan(&url)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", sql.ErrNoRows
		}
		return "", err
	}
	return url, nil
}

func (s *SQLiteStorage) Close() error {
	return s.db.Close()
}
