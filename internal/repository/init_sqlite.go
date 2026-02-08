package repository

import "database/sql"

type SQLiteInitializer struct {
	db *sql.DB
}

func NewSQLiteInitializer() (*SQLiteInitializer, error) {
	db, err := sql.Open("sqlite3", "orders.db")
	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
    CREATE TABLE IF NOT EXISTS orders (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        customer TEXT NOT NULL,
        products TEXT NOT NULL,
        total REAL NOT NULL,
        status TEXT NOT NULL
    )`)
	if err != nil {
		return nil, err
	}

	return &SQLiteInitializer{db: db}, nil
}
// Имплементриуем интерфейс DBInitializer

func (i *SQLiteInitializer) GetDB() *sql.DB {
	return i.db
}

func (i *SQLiteInitializer) Close() error {
	return i.db.Close()
}