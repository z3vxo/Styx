package db

import (
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
)

const (
	maxMachinesPerUser = 3
	staleMachineAge    = 15 * 24 * time.Hour
)

var errMachineLimit = errors.New("max machine limit reached")

type dbExecutor interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

func Hash(value, salt string) string {
	h := sha256.New()
	h.Write([]byte(salt))
	h.Write([]byte(value))
	return hex.EncodeToString(h.Sum(nil))
}

func (db *DB) AuthenticateUser(user, pass string) (bool, bool, error) {
	q := `SELECT password, PassSalt, IsRegistered FROM users WHERE username = ?`

	var storedPass string
	var passSalt string
	var isRegistered bool
	err := db.conn.QueryRow(q, user).Scan(&storedPass, &passSalt, &isRegistered)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, false, fmt.Errorf("unknown user")
		}
		return false, false, fmt.Errorf("failed db lookup: %w", err)
	}

	hashed := Hash(pass, passSalt)
	if subtle.ConstantTimeCompare([]byte(hashed), []byte(storedPass)) == 1 {
		return true, isRegistered, nil
	}
	return false, isRegistered, fmt.Errorf("invalid password")
}

func (db *DB) RegisterUserInsertFingerPrint(user, machine, license, product, serial, metaHash, salt string) (string, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return "", fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	userUUID, err := lookupUserUUID(tx, user)
	if err != nil {
		return "", err
	}
	if userUUID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return "", fmt.Errorf("generate user uuid: %w", err)
		}
		userUUID = id.String()
		if _, err := tx.Exec(`UPDATE users SET user_uuid = ? WHERE username = ?`, userUUID, user); err != nil {
			return "", fmt.Errorf("store user uuid: %w", err)
		}
	}

	if err := insertMachine(tx, userUUID, machine, license, product, serial, metaHash, salt); err != nil {
		return "", err
	}
	if _, err := tx.Exec(`UPDATE users SET IsRegistered = 1 WHERE username = ?`, user); err != nil {
		return "", fmt.Errorf("mark user registered: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit transaction: %w", err)
	}
	return userUUID, nil
}

type Machine struct {
	Id        int
	MachineId string
	LicenseId string
	ProductID string
	SerialId  string
	MetaHash  string
	Salt      string
	LastSeen  int64
}

func (db *DB) RegisterNewMachine(user, machine, license, product, serial, metaHash, salt string) (string, error) {
	tx, err := db.conn.Begin()
	if err != nil {
		return "", fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	userUUID, err := lookupUserUUID(tx, user)
	if err != nil {
		return "", err
	}
	if userUUID == "" {
		return "", fmt.Errorf("user %q has no uuid", user)
	}

	machines, err := listMachines(tx, userUUID)
	if err != nil {
		return "", err
	}

	if len(machines) >= maxMachinesPerUser {
		removed, err := deleteStaleMachines(tx, machines)
		if err != nil {
			return "", err
		}
		if removed == 0 || len(machines)-removed >= maxMachinesPerUser {
			return "", errMachineLimit
		}
	}

	if err := insertMachine(tx, userUUID, machine, license, product, serial, metaHash, salt); err != nil {
		return "", err
	}
	if err := tx.Commit(); err != nil {
		return "", fmt.Errorf("commit transaction: %w", err)
	}
	return userUUID, nil
}

func lookupUserUUID(q dbExecutor, user string) (string, error) {
	var userUUID string
	err := q.QueryRow(`SELECT user_uuid FROM users WHERE username = ?`, user).Scan(&userUUID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("unknown user")
		}
		return "", fmt.Errorf("failed getting user uuid: %w", err)
	}
	return userUUID, nil
}

func listMachines(q dbExecutor, userUUID string) ([]Machine, error) {
	rows, err := q.Query(`SELECT id, MachineID, LicenseID, ProductID, SerialID, MetaHash, Salt, LastSeen FROM user_machines WHERE user_uuid = ?`, userUUID)
	if err != nil {
		return nil, fmt.Errorf("failed querying machines: %w", err)
	}
	defer rows.Close()

	var machines []Machine
	for rows.Next() {
		var m Machine
		if err := rows.Scan(&m.Id, &m.MachineId, &m.LicenseId, &m.ProductID, &m.SerialId, &m.MetaHash, &m.Salt, &m.LastSeen); err != nil {
			return nil, fmt.Errorf("failed scanning machines: %w", err)
		}
		machines = append(machines, m)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed reading machines: %w", err)
	}
	return machines, nil
}

func insertMachine(q dbExecutor, userUUID, machine, license, product, serial, metaHash, salt string) error {
	const query = `INSERT INTO user_machines(user_uuid, MachineID, LicenseID, ProductID, SerialID, MetaHash, Salt, LastSeen) VALUES(?,?,?,?,?,?,?,?)`
	if _, err := q.Exec(query, userUUID, machine, license, product, serial, metaHash, salt, time.Now().Unix()); err != nil {
		return fmt.Errorf("failed inserting machine: %w", err)
	}
	return nil
}

func deleteStaleMachines(q dbExecutor, machines []Machine) (int, error) {
	cutoff := time.Now().Add(-staleMachineAge).Unix()
	removed := 0
	for _, m := range machines {
		if m.LastSeen > cutoff {
			continue
		}
		if _, err := q.Exec(`DELETE FROM user_machines WHERE id = ?`, m.Id); err != nil {
			return removed, fmt.Errorf("failed deleting stale machine: %w", err)
		}
		removed++
	}
	return removed, nil
}

func (db *DB) VerifyLicense(user string) (bool, int64, error) {

	return true, 1, nil
}
