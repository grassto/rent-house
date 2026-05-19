package model

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"time"
)

type SurveyLink struct {
	ID        int64      `json:"id"`
	AgentID   int64      `json:"agent_id"`
	Token     string     `json:"token"`
	Label     string     `json:"label"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	URL       string     `json:"url,omitempty"`
}

type SurveyLinkRepo struct {
	DB *sql.DB
}

func generateToken() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (r *SurveyLinkRepo) Create(agentID int64, label string) (*SurveyLink, error) {
	for i := 0; i < 5; i++ {
		token, err := generateToken()
		if err != nil {
			return nil, err
		}
		res, err := r.DB.Exec(
			`INSERT INTO survey_links (agent_id, token, label) VALUES (?, ?, ?)`,
			agentID, token, label,
		)
		if err != nil {
			continue
		}
		id, _ := res.LastInsertId()
		return r.GetByID(id)
	}
	return nil, errors.New("failed to create survey link")
}

func (r *SurveyLinkRepo) GetByID(id int64) (*SurveyLink, error) {
	var l SurveyLink
	var expires sql.NullTime
	err := r.DB.QueryRow(
		`SELECT id, agent_id, token, label, expires_at, created_at FROM survey_links WHERE id = ?`,
		id,
	).Scan(&l.ID, &l.AgentID, &l.Token, &l.Label, &expires, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	if expires.Valid {
		l.ExpiresAt = &expires.Time
	}
	return &l, nil
}

func (r *SurveyLinkRepo) GetByToken(token string) (*SurveyLink, error) {
	var l SurveyLink
	var expires sql.NullTime
	err := r.DB.QueryRow(
		`SELECT id, agent_id, token, label, expires_at, created_at FROM survey_links WHERE token = ?`,
		token,
	).Scan(&l.ID, &l.AgentID, &l.Token, &l.Label, &expires, &l.CreatedAt)
	if err != nil {
		return nil, err
	}
	if expires.Valid {
		l.ExpiresAt = &expires.Time
		if time.Now().After(*l.ExpiresAt) {
			return nil, errors.New("link expired")
		}
	}
	return &l, nil
}

func (r *SurveyLinkRepo) ListByAgent(agentID int64, limit int) ([]SurveyLink, error) {
	if limit <= 0 {
		limit = 50
	}
	rows, err := r.DB.Query(
		`SELECT id, agent_id, token, label, expires_at, created_at FROM survey_links WHERE agent_id = ? ORDER BY created_at DESC LIMIT ?`,
		agentID, limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []SurveyLink
	for rows.Next() {
		var l SurveyLink
		var expires sql.NullTime
		if err := rows.Scan(&l.ID, &l.AgentID, &l.Token, &l.Label, &expires, &l.CreatedAt); err != nil {
			return nil, err
		}
		if expires.Valid {
			l.ExpiresAt = &expires.Time
		}
		list = append(list, l)
	}
	return list, nil
}
