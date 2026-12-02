package db

import "fmt"

type InsertInfo struct {
	User     string
	Pass     string
	Salt     string
	Uuid     string
	PlanName string
	Expires  int64
	Started  int64
}

func (db *DB) InsertNewSignedUpUser(info InsertInfo) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("failed starting tx")
	}

	q := `INSERT INTO users(username, password, user_uuid, IsRegistered, IsAdmin, PassSalt) VALUES(?,?,?,?,?,?)`

	HashedPass := Hash(info.Pass, info.Salt)
	_, err = tx.Exec(q, info.User, HashedPass, info.Uuid, 1, 0, info.Salt)
	if err != nil {
		tx.Rollback()
		return err
	}

	// `CREATE TABLE IF NOT EXISTS licenses(
	// 	id INTEGER PRIMARY KEY,
	// 	user_uuid TEXT NOT NULL DEFAULT '',
	// 	PlanName TEXT NOT NULL DEFAULT ''
	// 	StartedAt INTEGER NOT NULL DEFAULT 0,
	// 	ExpiresAt INTEGER NOT NULL DEFAULT 0,
	// 	FOREIGN KEY(user_uuid) REFERENCES users(user_uuid) ON DELETE CASCADE
	// );`,
	q2 := `INSERT INTO licenses(user_uuid, PlanName,StartedAt,ExpiresAt) VALUES(?,?,?,?)`

	_, err = tx.Exec(q2, info.Uuid, info.PlanName, info.Started, info.Expires)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		tx.Rollback()
		return err
	}

	return nil

}
