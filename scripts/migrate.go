package main

import (
	"log"
	"os"

	"github.com/KhalidShikur/KAL-Blog/internal/config"
	"github.com/KhalidShikur/KAL-Blog/pkg/database"
)

func main() {
	log.Println("🚀 Running KAL Blog database migrations...")

	cfg := config.Load()

	dbConfig := database.Config{
		Host:     cfg.DBHost,
		Port:     cfg.DBPort,
		User:     cfg.DBUser,
		Password: cfg.DBPassword,
		Name:     cfg.DBName,
		SSLMode:  cfg.DBSSLMode,
	}

	db, err := database.NewDB(dbConfig)
	if err != nil {
		log.Fatalf("❌ Failed to connect to database: %v", err)
	}
	defer db.Close()

	migrationPath := "migrations/001_initial_schema.sql"
	migrationSql, err := os.ReadFile(migrationPath)
	if err != nil {
		log.Fatalf("❌ Failed to read migration file: %v", err)
	}

	if _, err := db.Exec(string(migrationSql)); err != nil {
		log.Fatalf("❌ Migration failed: %v", err)
	}

	log.Println("✅ Database migrations completed successfully!")
}
