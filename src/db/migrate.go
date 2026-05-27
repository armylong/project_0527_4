package db

import (
	"database/sql"
	"fmt"
)

func Migrate(db *sql.DB) error {
	schema := `
	CREATE TABLE IF NOT EXISTS customers (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		tier VARCHAR(50) NOT NULL CHECK (tier IN ('enterprise', 'premium', 'standard', 'basic')),
		contract_value DECIMAL(12,2) NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS roadmap_items (
		id SERIAL PRIMARY KEY,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		stage VARCHAR(50) NOT NULL CHECK (stage IN ('discovery', 'planning', 'development', 'testing', 'deployment', 'completed')),
		target_date DATE NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS commitments (
		id SERIAL PRIMARY KEY,
		customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
		item_id INTEGER NOT NULL REFERENCES roadmap_items(id) ON DELETE CASCADE,
		title VARCHAR(255) NOT NULL,
		description TEXT,
		window_end DATE NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'in_progress', 'completed', 'overdue')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS owner_updates (
		id SERIAL PRIMARY KEY,
		commitment_id INTEGER NOT NULL REFERENCES commitments(id) ON DELETE CASCADE,
		content TEXT NOT NULL,
		author VARCHAR(255) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS delay_events (
		id SERIAL PRIMARY KEY,
		commitment_id INTEGER NOT NULL REFERENCES commitments(id) ON DELETE CASCADE,
		reason VARCHAR(255) NOT NULL,
		days INTEGER NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS risk_scores (
		id SERIAL PRIMARY KEY,
		commitment_id INTEGER NOT NULL UNIQUE REFERENCES commitments(id) ON DELETE CASCADE,
		score DECIMAL(5,2) NOT NULL,
		level VARCHAR(50) NOT NULL CHECK (level IN ('low', 'medium', 'high', 'critical')),
		reasons TEXT,
		calculated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS communication_notes (
		id SERIAL PRIMARY KEY,
		customer_id INTEGER NOT NULL REFERENCES customers(id) ON DELETE CASCADE,
		summary TEXT NOT NULL,
		author VARCHAR(255) NOT NULL,
		type VARCHAR(50) NOT NULL CHECK (type IN ('meeting', 'email', 'call', 'other')),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS score_rules (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL UNIQUE,
		description TEXT,
		weight DECIMAL(5,2) NOT NULL,
		category VARCHAR(50) NOT NULL CHECK (category IN ('time_window', 'update_frequency', 'delay_history', 'stage', 'customer_tier')),
		is_active BOOLEAN DEFAULT TRUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE INDEX IF NOT EXISTS idx_commitments_customer ON commitments(customer_id);
	CREATE INDEX IF NOT EXISTS idx_commitments_item ON commitments(item_id);
	CREATE INDEX IF NOT EXISTS idx_commitments_status ON commitments(status);
	CREATE INDEX IF NOT EXISTS idx_commitments_window_end ON commitments(window_end);
	CREATE INDEX IF NOT EXISTS idx_owner_updates_commitment ON owner_updates(commitment_id);
	CREATE INDEX IF NOT EXISTS idx_delay_events_commitment ON delay_events(commitment_id);
	CREATE INDEX IF NOT EXISTS idx_risk_scores_commitment ON risk_scores(commitment_id);
	CREATE INDEX IF NOT EXISTS idx_communication_notes_customer ON communication_notes(customer_id);
	CREATE INDEX IF NOT EXISTS idx_score_rules_category ON score_rules(category);
	`

	_, err := db.Exec(schema)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	return nil
}

func DropTables(db *sql.DB) error {
	drop := `
	DROP TABLE IF EXISTS score_rules CASCADE;
	DROP TABLE IF EXISTS communication_notes CASCADE;
	DROP TABLE IF EXISTS risk_scores CASCADE;
	DROP TABLE IF EXISTS delay_events CASCADE;
	DROP TABLE IF EXISTS owner_updates CASCADE;
	DROP TABLE IF EXISTS commitments CASCADE;
	DROP TABLE IF EXISTS roadmap_items CASCADE;
	DROP TABLE IF EXISTS customers CASCADE;
	`

	_, err := db.Exec(drop)
	if err != nil {
		return fmt.Errorf("failed to drop tables: %w", err)
	}

	return nil
}
