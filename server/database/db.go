package database

import (
	"database/sql"
	"log"

	_ "github.com/mattn/go-sqlite3"
)

func Init(dbPath string) *sql.DB {
	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_foreign_keys=on")
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	migrate(db)
	return db
}

func migrate(db *sql.DB) {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS agents (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			username      TEXT NOT NULL UNIQUE,
			password_hash TEXT NOT NULL,
			display_name  TEXT NOT NULL DEFAULT '',
			created_at    DATETIME DEFAULT (datetime('now','localtime'))
		)`,
		`CREATE TABLE IF NOT EXISTS survey_links (
			id         INTEGER PRIMARY KEY AUTOINCREMENT,
			agent_id   INTEGER NOT NULL,
			token      TEXT NOT NULL UNIQUE,
			label      TEXT DEFAULT '',
			expires_at DATETIME,
			created_at DATETIME DEFAULT (datetime('now','localtime')),
			FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE
		)`,
		`CREATE TABLE IF NOT EXISTS submissions (
			id            INTEGER PRIMARY KEY AUTOINCREMENT,
			agent_id      INTEGER NOT NULL,
			link_id       INTEGER NOT NULL,
			answers       TEXT NOT NULL,
			contact_name  TEXT DEFAULT '',
			contact_phone TEXT DEFAULT '',
			status        TEXT NOT NULL DEFAULT 'pending',
			agent_note    TEXT DEFAULT '',
			created_at    DATETIME DEFAULT (datetime('now','localtime')),
			FOREIGN KEY (agent_id) REFERENCES agents(id) ON DELETE CASCADE,
			FOREIGN KEY (link_id) REFERENCES survey_links(id) ON DELETE CASCADE
		)`,
		`CREATE INDEX IF NOT EXISTS idx_survey_links_agent ON survey_links(agent_id)`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_agent ON submissions(agent_id)`,
		`CREATE INDEX IF NOT EXISTS idx_submissions_created ON submissions(created_at DESC)`,
	}
	for _, s := range stmts {
		if _, err := db.Exec(s); err != nil {
			log.Fatalf("migration failed: %v\nSQL: %s", err, s)
		}
	}
	log.Println("database migration complete")
}
