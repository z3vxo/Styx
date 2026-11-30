package main

import (
	"log"
	"os"
	"styx-backend/internal/setup"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "setup" {
		if err := setup.Run(); err != nil {
			log.Fatal(err)
		}
	}
}
