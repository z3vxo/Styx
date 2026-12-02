package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

var migrations = []string{
	`CREATE TABLE IF NOT EXISTS users(
		id INTEGER PRIMARY KEY,
		user_uuid TEXT NOT NULL UNIQUE DEFAULT '',
		username TEXT NOT NULL  UNIQUE DEFAULT '',
		password TEXT NOT NULL  UNIQUE DEFAULT '',
		PassSalt TEXT NOT NULL  UNIQUE DEFAULT '',
		IsRegistered INTEGER NOT NULL DEFAULT 0,
		IsAdmin      INTEGER NOT NULL DEFAULT 0
	);`,
	`CREATE TABLE IF NOT EXISTS user_machines(
		id INTEGER PRIMARY KEY,
		user_uuid TEXT NOT NULL  DEFAULT '',
		MachineID TEXT NOT NULL  DEFAULT '',
		LicenseID TEXT NOT NULL  DEFAULT '',
		ProductID TEXT NOT NULL  DEFAULT '',
		SerialID TEXT NOT NULL  DEFAULT '',
		MetaHash TEXT NOT NULL  DEFAULT '',
		Salt TEXT NOT NULL      DEFAULT '',
		LastSeen INTEGER NOT NULL DEFAULT 0,
		RegisteredAt TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY(user_uuid) REFERENCES users(user_uuid) ON DELETE CASCADE
	);`,
	`CREATE TABLE IF NOT EXISTS licenses(
		id INTEGER PRIMARY KEY,
		user_uuid TEXT NOT NULL DEFAULT '',
		PlanName TEXT NOT NULL DEFAULT '',
		StartedAt INTEGER NOT NULL DEFAULT 0,
		ExpiresAt INTEGER NOT NULL DEFAULT 0,
		FOREIGN KEY(user_uuid) REFERENCES users(user_uuid) ON DELETE CASCADE
	);`,
}

type DB struct {
	conn *sql.DB
}

func New() (*DB, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	dbPath := filepath.Join(home, ".local", "share", "styx-backend", "database", "app.db")

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, err
	}

	return &DB{conn: conn}, nil
}

func Setup(path string) error {
	conn, err := sql.Open("sqlite", path)
	if err != nil {
		return err
	}
	if err := conn.Ping(); err != nil {
		return err
	}

	for _, m := range migrations {
		_, err := conn.Exec(m)
		if err != nil {
			return err
		}
	}
	return nil
}
