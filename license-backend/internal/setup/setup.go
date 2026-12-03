package setup

import (
	"os"
	"path/filepath"
	"styx-backend/internal/db"
)

func Run() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	base := filepath.Join(home, ".local", "share", "styx-backend")
	if err := os.MkdirAll(home, 0755); err != nil {
		return err
	}

	dirs := []string{
		"database",
		"code",
		"code/objects",
		"code/cfg",
		"code/includes",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(base, dir), 0755); err != nil {
			return err
		}
	}

	dbPath := filepath.Join(base, "database", "app.db")

	if err := db.Setup(dbPath); err != nil {
		return err
	}

	return nil

}
