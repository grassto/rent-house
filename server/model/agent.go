package model

import (
	"database/sql"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Agent struct {
	ID          int64     `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	CreatedAt   time.Time `json:"created_at"`
}

type AgentRepo struct {
	DB *sql.DB
}

func (r *AgentRepo) GetByUsername(username string) (*Agent, string, error) {
	var a Agent
	var hash string
	err := r.DB.QueryRow(
		`SELECT id, username, password_hash, display_name, created_at FROM agents WHERE username = ?`,
		username,
	).Scan(&a.ID, &a.Username, &hash, &a.DisplayName, &a.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, "", err
		}
		return nil, "", err
	}
	return &a, hash, nil
}

func (r *AgentRepo) GetByID(id int64) (*Agent, error) {
	var a Agent
	err := r.DB.QueryRow(
		`SELECT id, username, display_name, created_at FROM agents WHERE id = ?`,
		id,
	).Scan(&a.ID, &a.Username, &a.DisplayName, &a.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}
