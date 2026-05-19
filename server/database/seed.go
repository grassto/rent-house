package database

import (
	"database/sql"
	"log"

	"golang.org/x/crypto/bcrypt"
)

func SeedAdmin(db *sql.DB, username, password, displayName string) {
	var count int
	if err := db.QueryRow(`SELECT COUNT(*) FROM agents`).Scan(&count); err != nil {
		log.Fatalf("seed failed: %v", err)
	}
	if count > 0 {
		return
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("seed failed: %v", err)
	}
	_, err = db.Exec(
		`INSERT INTO agents (username, password_hash, display_name) VALUES (?, ?, ?)`,
		username, string(hash), displayName,
	)
	if err != nil {
		log.Fatalf("seed failed: %v", err)
	}
	log.Printf("seeded default agent: %s", username)
}
