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

// MachineInfo is the fingerprint stored for a registered machine.
type MachineInfo struct {
	MachineID string
	LicenseID string
	ProductID string
	SerialID  string
	MetaHash  string
	Salt      string
}

func Hash(value, salt string) string {
	h := sha256.New()
	h.Write([]byte(salt))
	h.Write([]byte(value))
	return hex.EncodeToString(h.Sum(nil))
}

type credentials struct {
	valid        bool
	isRegistered bool
	isAdmin      bool
}

// authenticate does the shared lookup and password check. Callers decide which
// flags they require (users only need valid+isRegistered, admins need isAdmin).
func (db *DB) authenticate(user, pass string) (credentials, error) {
	const q = `SELECT password, PassSalt, IsRegistered, IsAdmin FROM users WHERE username = ?`

	var storedPass, passSalt string
	var creds credentials
	err := db.conn.QueryRow(q, user).Scan(&storedPass, &passSalt, &creds.isRegistered, &creds.isAdmin)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return credentials{}, fmt.Errorf("unknown user")
		}
		return credentials{}, fmt.Errorf("failed db lookup: %w", err)
	}

	hashed := Hash(pass, passSalt)
	creds.valid = subtle.ConstantTimeCompare([]byte(hashed), []byte(storedPass)) == 1
	return creds, nil
}

func (db *DB) AuthenticateUser(user, pass string) (bool, bool, error) {
	creds, err := db.authenticate(user, pass)
	if err != nil {
		return false, false, err
	}
	if !creds.valid {
		return false, creds.isRegistered, fmt.Errorf("invalid password")
	}
	return true, creds.isRegistered, nil
}

func (db *DB) AuthenticateAdminUser(user, pass string) (bool, error) {
	creds, err := db.authenticate(user, pass)
	if err != nil {
		return false, err
	}
	if !creds.valid {
		return false, fmt.Errorf("invalid password")
	}
	if !creds.isAdmin {
		return false, fmt.Errorf("invalid permissions")
	}
	return true, nil
}

func (db *DB) withTx(fn func(tx *sql.Tx) error) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback()

	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

func (db *DB) RegisterUserInsertFingerPrint(user string, m MachineInfo) (string, error) {
	var userUUID string
	err := db.withTx(func(tx *sql.Tx) error {
		var err error
		userUUID, err = lookupUserUUID(tx, user)
		if err != nil {
			return err
		}
		if userUUID == "" {
			id, err := uuid.NewV7()
			if err != nil {
				return fmt.Errorf("generate user uuid: %w", err)
			}
			userUUID = id.String()
			if _, err := tx.Exec(`UPDATE users SET user_uuid = ? WHERE username = ?`, userUUID, user); err != nil {
				return fmt.Errorf("store user uuid: %w", err)
			}
		}

		if err := insertMachine(tx, userUUID, m); err != nil {
			return err
		}
		if _, err := tx.Exec(`UPDATE users SET IsRegistered = 1 WHERE username = ?`, user); err != nil {
			return fmt.Errorf("mark user registered: %w", err)
		}
		return nil
	})
	if err != nil {
		return "", err
	}
	return userUUID, nil
}

func (db *DB) RegisterNewMachine(user string, m MachineInfo) (string, error) {
	var userUUID string
	err := db.withTx(func(tx *sql.Tx) error {
		var err error
		userUUID, err = lookupUserUUID(tx, user)
		if err != nil {
			return err
		}
		if userUUID == "" {
			return fmt.Errorf("user %q has no uuid", user)
		}

		count, err := countMachines(tx, userUUID)
		if err != nil {
			return err
		}

		if count >= maxMachinesPerUser {
			removed, err := deleteStaleMachines(tx, userUUID)
			if err != nil {
				return err
			}
			if count-removed >= maxMachinesPerUser {
				return errMachineLimit
			}
		}

		return insertMachine(tx, userUUID, m)
	})
	if err != nil {
		return "", err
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

func countMachines(q dbExecutor, userUUID string) (int, error) {
	var count int
	if err := q.QueryRow(`SELECT COUNT(*) FROM user_machines WHERE user_uuid = ?`, userUUID).Scan(&count); err != nil {
		return 0, fmt.Errorf("failed counting machines: %w", err)
	}
	return count, nil
}

func insertMachine(q dbExecutor, userUUID string, m MachineInfo) error {
	const query = `INSERT INTO user_machines(user_uuid, MachineID, LicenseID, ProductID, SerialID, MetaHash, Salt, LastSeen) VALUES(?,?,?,?,?,?,?,?)`
	_, err := q.Exec(query, userUUID, m.MachineID, m.LicenseID, m.ProductID, m.SerialID, m.MetaHash, m.Salt, time.Now().Unix())
	if err != nil {
		return fmt.Errorf("failed inserting machine: %w", err)
	}
	return nil
}

func deleteStaleMachines(q dbExecutor, userUUID string) (int, error) {
	cutoff := time.Now().Add(-staleMachineAge).Unix()
	res, err := q.Exec(`DELETE FROM user_machines WHERE user_uuid = ? AND LastSeen <= ?`, userUUID, cutoff)
	if err != nil {
		return 0, fmt.Errorf("failed deleting stale machines: %w", err)
	}
	removed, err := res.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("failed counting removed machines: %w", err)
	}
	return int(removed), nil
}

func (db *DB) VerifyLicense(user string) (int64, error) {
	uuid, err := lookupUserUUID(db.conn, user)
	if err != nil {
		return 0, err
	}

	var expires int64
	err = db.conn.QueryRow(`SELECT ExpiresAt FROM licenses WHERE user_uuid = ?`, uuid).Scan(&expires)
	if err != nil {
		return 0, fmt.Errorf("failed retreiving expires at: %w", err)
	}

	if time.Now().Unix() >= expires {
		return 0, fmt.Errorf("license is expired")
	}

	return expires, nil
}

func (db *DB) GetUUID(user string) (string, error) {
	return lookupUserUUID(db.conn, user)
}
