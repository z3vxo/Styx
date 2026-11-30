package db

import "database/sql"

//	var migrations = []string {
//		1
//	}
type DB struct {
	conn *sql.DB
}

func New() *DB {
	return &DB{}
}

func Setup(path string) error {
	return nil
}
