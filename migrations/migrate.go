package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // or your database
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	var (
		dbURL  string
		action string
	)

	flag.StringVar(&dbURL, "db-url", os.Getenv("DATABASE_URL"), "Database connection string")
	flag.StringVar(&action, "action", "", "Migration action (up/down)")
	flag.Parse()

	if dbURL == "" {
		log.Fatal("Database URL is required")
	}

	m, err := migrate.New(
		"file://migrations/scripts",
		dbURL,
	)
	if err != nil {
		log.Fatal(err)
	}

	switch action {
	case "up":
		if err := m.Up(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
	case "down":
		if err := m.Down(); err != nil && err != migrate.ErrNoChange {
			log.Fatal(err)
		}
	default:
		log.Fatal("Invalid action. Use 'up' or 'down'")
	}

	fmt.Printf("Migration '%s' completed successfully\n", action)
}
