package main

import (
	"log"
	"os"
	"styx-backend/internal/server"
	"styx-backend/internal/setup"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("Requires sub command 'setup' or 'run'")
	}
	switch os.Args[1] {
	case "setup":
		if err := setup.Run(); err != nil {
			log.Fatal(err)
		}
		break
	case "run":
		s, err := server.New()
		if err != nil {
			log.Fatal(err)
		}
		if err := s.Run(); err != nil {
			log.Fatal(err)
		}
		break
	default:
		log.Fatal("Unknown subcommand, use 'setup' or 'run'")

	}
}
