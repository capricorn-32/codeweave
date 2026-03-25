package db

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	_ "github.com/lib/pq"
)

type Database struct {
	*sql.DB
}

func NewDatabase(dsn string, maxConnections int) (*Database, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(maxConnections)
	db.SetMaxIdleConns(maxConnections / 2)
	db.SetConnMaxLifetime(time.Hour)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Database{DB: db}, nil
}

func (db *Database) InitializeSchema(ctx context.Context) error {
	schemaStatements := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id VARCHAR(36) PRIMARY KEY,
			email VARCHAR(255) UNIQUE NOT NULL,
			username VARCHAR(100) NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			avatar_url TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id VARCHAR(36) PRIMARY KEY,
			name VARCHAR(255) NOT NULL,
			description TEXT,
			owner_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			is_public BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS collaborators (
			id VARCHAR(36) PRIMARY KEY,
			session_id VARCHAR(36) NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
			user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			role VARCHAR(50) NOT NULL DEFAULT 'editor',
			joined_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			UNIQUE(session_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS files (
			id VARCHAR(36) PRIMARY KEY,
			session_id VARCHAR(36) NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
			name VARCHAR(255) NOT NULL,
			content TEXT,
			language VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS versions (
			id VARCHAR(36) PRIMARY KEY,
			file_id VARCHAR(36) NOT NULL REFERENCES files(id) ON DELETE CASCADE,
			content TEXT,
			created_by VARCHAR(36) REFERENCES users(id) ON DELETE SET NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contests (
			id VARCHAR(36) PRIMARY KEY,
			title VARCHAR(255) NOT NULL,
			description TEXT,
			owner_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			starts_at TIMESTAMP NOT NULL,
			ends_at TIMESTAMP NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contest_problems (
			id VARCHAR(36) PRIMARY KEY,
			contest_id VARCHAR(36) NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
			title VARCHAR(255) NOT NULL,
			difficulty VARCHAR(20) NOT NULL,
			statement TEXT NOT NULL,
			constraints_json TEXT NOT NULL,
			examples_json TEXT NOT NULL,
			input_format TEXT NOT NULL DEFAULT '',
			output_format TEXT NOT NULL DEFAULT '',
			starter_code TEXT NOT NULL,
			function_name VARCHAR(120) NOT NULL,
			correct_solution TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`ALTER TABLE contest_problems ADD COLUMN IF NOT EXISTS input_format TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE contest_problems ADD COLUMN IF NOT EXISTS output_format TEXT NOT NULL DEFAULT ''`,
		`CREATE TABLE IF NOT EXISTS contest_test_cases (
			id VARCHAR(36) PRIMARY KEY,
			problem_id VARCHAR(36) NOT NULL REFERENCES contest_problems(id) ON DELETE CASCADE,
			case_type VARCHAR(20) NOT NULL,
			order_index INT NOT NULL,
			input_json TEXT NOT NULL,
			expected_json TEXT NOT NULL,
			explanation TEXT,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS contest_submissions (
			id VARCHAR(36) PRIMARY KEY,
			contest_id VARCHAR(36) NOT NULL REFERENCES contests(id) ON DELETE CASCADE,
			problem_id VARCHAR(36) NOT NULL REFERENCES contest_problems(id) ON DELETE CASCADE,
			user_id VARCHAR(36) NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			code TEXT NOT NULL,
			verdict VARCHAR(32) NOT NULL,
			passed_count INT NOT NULL,
			total_count INT NOT NULL,
			is_sample_run BOOLEAN NOT NULL DEFAULT FALSE,
			result_json TEXT NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE INDEX IF NOT EXISTS idx_sessions_owner ON sessions(owner_id)`,
		`CREATE INDEX IF NOT EXISTS idx_files_session ON files(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_versions_file ON versions(file_id)`,
		`CREATE INDEX IF NOT EXISTS idx_collaborators_session ON collaborators(session_id)`,
		`CREATE INDEX IF NOT EXISTS idx_contests_owner ON contests(owner_id)`,
		`CREATE INDEX IF NOT EXISTS idx_contests_time ON contests(starts_at, ends_at)`,
		`CREATE INDEX IF NOT EXISTS idx_contest_problems_contest ON contest_problems(contest_id)`,
		`CREATE INDEX IF NOT EXISTS idx_contest_test_cases_problem ON contest_test_cases(problem_id, case_type, order_index)`,
		`CREATE INDEX IF NOT EXISTS idx_contest_submissions_user_problem ON contest_submissions(user_id, contest_id, problem_id, created_at DESC)`,
	}

	for _, stmt := range schemaStatements {
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("initialize schema statement failed: %w", err)
		}
	}
	return nil
}

func (db *Database) Close() error {
	return db.DB.Close()
}
