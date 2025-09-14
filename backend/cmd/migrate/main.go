package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"f1-dashboard-backend/pkg/database"
)

func main() {
	var (
		action = flag.String("action", "up", "Migration action: up, down, status")
	)
	flag.Parse()

	// Initialize database connection
	db, err := database.InitDB()
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	switch *action {
	case "up":
		if err := database.RunMigrations(db); err != nil {
			log.Fatalf("Failed to run migrations: %v", err)
		}
		fmt.Println("Migrations completed successfully")
	case "down":
		if err := database.RollbackMigrations(db); err != nil {
			log.Fatalf("Failed to rollback migrations: %v", err)
		}
		fmt.Println("Migration rollback completed successfully")
	case "status":
		version, dirty, err := database.GetMigrationStatus(db)
		if err != nil {
			log.Fatalf("Failed to get migration status: %v", err)
		}
		fmt.Printf("Migration status - Version: %d, Dirty: %v\n", version, dirty)
	default:
		fmt.Printf("Unknown action: %s\n", *action)
		fmt.Println("Available actions: up, down, status")
		os.Exit(1)
	}
}
