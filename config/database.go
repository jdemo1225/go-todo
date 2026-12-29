package config

import (
	"database/sql"
	"errors"
	"fmt"
	_ "modernc.org/sqlite"
	"os"
)

// Database opens the SQLite file DB_PATH names, creating the file and its tables when they do not
// exist yet.
func Database() (*sql.DB, error) {
	path := os.Getenv("DB_PATH")

	// SQLite takes an empty name for a temporary database, so an empty DB_PATH counts as unset.
	if path == "" {
		return nil, errors.New("DB_PATH not set in .env")
	}

	database, err := sql.Open("sqlite", path)

	if err != nil {
		return nil, fmt.Errorf("could not open the database file %s, set by DB_PATH: %w", path, err)
	}

	// SQLite allows one writer at a time. With one connection, requests wait for each other
	// instead of failing with "database is locked".
	database.SetMaxOpenConns(1)

	// sql.Open does not touch the file; Ping does.
	if err = database.Ping(); err != nil {
		database.Close()
		return nil, fmt.Errorf("could not open the database file %s, set by DB_PATH: %w", path, err)
	}

	// AUTOINCREMENT keeps the id of a deleted todo from being used again. Browsers cache the
	// redirects of /delete/{id} and /complete/{id}, so a reused id would not reach the server.
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS todos (
		    id INTEGER PRIMARY KEY AUTOINCREMENT,
		    item TEXT NOT NULL,
		    completed INTEGER NOT NULL DEFAULT 0
		);
	`)

	if err != nil {
		database.Close()
		return nil, fmt.Errorf("could not create the todos table in %s, set by DB_PATH: %w", path, err)
	}

	// The history. An entry has its own copy of the todo's item, so that a deleted todo still shows
	// by name. time is in Unix seconds.
	_, err = database.Exec(`
		CREATE TABLE IF NOT EXISTS todo_events (
		    id INTEGER PRIMARY KEY,
		    todo_id INTEGER NOT NULL,
		    item TEXT NOT NULL,
		    action TEXT NOT NULL,
		    time INTEGER NOT NULL
		);
	`)

	if err != nil {
		database.Close()
		return nil, fmt.Errorf("could not create the todo_events table in %s, set by DB_PATH: %w", path, err)
	}

	return database, nil
}
