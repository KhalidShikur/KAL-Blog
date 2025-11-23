package database

import (
	"database/sql"
	"fmt"
	"log"
	"time"
)

type DB struct {
	*sql.DB
}

type Config struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
}

func NewDB(conf Config) (*DB, error) {
	connString := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		conf.Host, conf.Port, conf.User, conf.Password, conf.Name, conf.SSLMode)

	log.Printf("🔧 Attempting to connect to database: %s@%s:%s/%s", conf.User, conf.Host, conf.Port, conf.Name)

	db, err := sql.Open("postgres", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(25)
	db.SetConnMaxLifetime(time.Minute * 5)

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	log.Println("✅ Successfully connected to PostgreSQL database")
	log.Printf("📊 Connection pool configured: MaxOpenConns=25, MaxIdleConns=25, ConnMaxLifetime=5m")

	return &DB{db}, nil
}

func (db *DB) Close() error {
	log.Println("🔌 Closing database connection pool...")
	return db.DB.Close()
}

func (db *DB) HealthCheck() error {
	var result int

	err := db.QueryRow("SELECT 1").Scan(&result)
	if err != nil {
		return fmt.Errorf("database health check failed: %w", err)
	}

	return nil
}

func (db *DB) Stats() sql.DBStats {
	return db.DB.Stats()
}
