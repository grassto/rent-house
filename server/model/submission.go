package model

import (
	"database/sql"
	"encoding/json"
	"time"
)

type Submission struct {
	ID           int64           `json:"id"`
	AgentID      int64           `json:"agent_id"`
	LinkID       int64           `json:"link_id"`
	Answers      json.RawMessage `json:"answers"`
	ContactName  string          `json:"contact_name"`
	ContactPhone string          `json:"contact_phone"`
	Status       string          `json:"status"`
	AgentNote    string          `json:"agent_note"`
	CreatedAt    time.Time       `json:"created_at"`
	LinkLabel    string          `json:"link_label,omitempty"`
	Summary      string          `json:"summary,omitempty"`
}

type SubmissionRepo struct {
	DB *sql.DB
}

func (r *SubmissionRepo) Create(agentID, linkID int64, answers json.RawMessage, contactName, contactPhone string) (*Submission, error) {
	res, err := r.DB.Exec(
		`INSERT INTO submissions (agent_id, link_id, answers, contact_name, contact_phone, status) VALUES (?, ?, ?, ?, ?, 'pending')`,
		agentID, linkID, string(answers), contactName, contactPhone,
	)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	return r.GetByID(id, agentID)
}

func (r *SubmissionRepo) GetByID(id, agentID int64) (*Submission, error) {
	var s Submission
	var answers string
	err := r.DB.QueryRow(`
		SELECT s.id, s.agent_id, s.link_id, s.answers, s.contact_name, s.contact_phone,
		       s.status, s.agent_note, s.created_at, COALESCE(l.label, '')
		FROM submissions s
		LEFT JOIN survey_links l ON l.id = s.link_id
		WHERE s.id = ? AND s.agent_id = ?`,
		id, agentID,
	).Scan(&s.ID, &s.AgentID, &s.LinkID, &answers, &s.ContactName, &s.ContactPhone,
		&s.Status, &s.AgentNote, &s.CreatedAt, &s.LinkLabel)
	if err != nil {
		return nil, err
	}
	s.Answers = json.RawMessage(answers)
	s.Summary = buildSummary(s.Answers)
	return &s, nil
}

func (r *SubmissionRepo) ListByAgent(agentID int64, status string, page, pageSize int) ([]Submission, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	offset := (page - 1) * pageSize

	countQuery := `SELECT COUNT(*) FROM submissions WHERE agent_id = ?`
	listQuery := `
		SELECT s.id, s.agent_id, s.link_id, s.answers, s.contact_name, s.contact_phone,
		       s.status, s.agent_note, s.created_at, COALESCE(l.label, '')
		FROM submissions s
		LEFT JOIN survey_links l ON l.id = s.link_id
		WHERE s.agent_id = ?`
	args := []interface{}{agentID}
	if status != "" {
		countQuery += ` AND status = ?`
		listQuery += ` AND s.status = ?`
		args = append(args, status)
	}
	listQuery += ` ORDER BY s.created_at DESC LIMIT ? OFFSET ?`

	var total int
	if err := r.DB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	listArgs := append(append([]interface{}{}, args...), pageSize, offset)
	rows, err := r.DB.Query(listQuery, listArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var list []Submission
	for rows.Next() {
		var s Submission
		var answers string
		if err := rows.Scan(&s.ID, &s.AgentID, &s.LinkID, &answers, &s.ContactName, &s.ContactPhone,
			&s.Status, &s.AgentNote, &s.CreatedAt, &s.LinkLabel); err != nil {
			return nil, 0, err
		}
		s.Answers = json.RawMessage(answers)
		s.Summary = buildSummary(s.Answers)
		list = append(list, s)
	}
	return list, total, nil
}

func (r *SubmissionRepo) Update(id, agentID int64, status, note string) (*Submission, error) {
	_, err := r.DB.Exec(
		`UPDATE submissions SET status = ?, agent_note = ? WHERE id = ? AND agent_id = ?`,
		status, note, id, agentID,
	)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id, agentID)
}

type answerSummary struct {
	Locations    []string `json:"locations"`
	LocationOther string  `json:"location_other"`
	Budget       string   `json:"budget"`
	MoveIn       string   `json:"move_in"`
}

func buildSummary(raw json.RawMessage) string {
	var a answerSummary
	if err := json.Unmarshal(raw, &a); err != nil {
		return ""
	}
	loc := ""
	if len(a.Locations) > 0 {
		loc = a.Locations[0]
	} else if a.LocationOther != "" {
		loc = a.LocationOther
	}
	parts := []string{}
	if loc != "" {
		parts = append(parts, loc)
	}
	if a.Budget != "" {
		parts = append(parts, a.Budget)
	}
	if a.MoveIn != "" {
		parts = append(parts, a.MoveIn)
	}
	if len(parts) == 0 {
		return "新需求"
	}
	s := parts[0]
	for i := 1; i < len(parts); i++ {
		s += " · " + parts[i]
	}
	return s
}
