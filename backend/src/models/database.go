package models

import (
	"database/sql"
	"fmt"
	"log"
)

var SchemaSQL = `
CREATE TABLE IF NOT EXISTS weighing_barcodes (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    responsible_person VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS fresh_skus (
    id SERIAL PRIMARY KEY,
    barcode_id INTEGER REFERENCES weighing_barcodes(id),
    code VARCHAR(50) NOT NULL UNIQUE,
    type VARCHAR(50) NOT NULL,
    batch VARCHAR(50),
    priority INTEGER DEFAULT 0,
    remark TEXT,
    status VARCHAR(30) NOT NULL DEFAULT 'active'
);

CREATE TABLE IF NOT EXISTS scale_templates (
    id SERIAL PRIMARY KEY,
    rule_code VARCHAR(50) NOT NULL UNIQUE,
    threshold DECIMAL(10,2) NOT NULL DEFAULT 0,
    weight DECIMAL(5,2) NOT NULL DEFAULT 1.0,
    effective_at TIMESTAMP NOT NULL,
    expired_at TIMESTAMP,
    description TEXT
);

CREATE TABLE IF NOT EXISTS price_periods (
    id SERIAL PRIMARY KEY,
    barcode_id INTEGER REFERENCES weighing_barcodes(id),
    anomaly_type VARCHAR(50) NOT NULL,
    severity VARCHAR(20) NOT NULL DEFAULT 'medium',
    hit_reason TEXT,
    handler VARCHAR(100),
    deadline TIMESTAMP,
    closed_at TIMESTAMP,
    status VARCHAR(30) NOT NULL DEFAULT 'open'
);

CREATE TABLE IF NOT EXISTS anomaly_receipts (
    id SERIAL PRIMARY KEY,
    evidence_code VARCHAR(50) NOT NULL UNIQUE,
    source VARCHAR(100) NOT NULL,
    summary TEXT,
    attachment VARCHAR(200),
    collected_at TIMESTAMP NOT NULL DEFAULT NOW(),
    confirmer VARCHAR(100)
);

CREATE TABLE IF NOT EXISTS loss_records (
    id SERIAL PRIMARY KEY,
    metric_name VARCHAR(200) NOT NULL,
    period VARCHAR(50) NOT NULL,
    current_value DECIMAL(10,2) NOT NULL DEFAULT 0,
    target_value DECIMAL(10,2) NOT NULL DEFAULT 0,
    trend VARCHAR(10),
    explanation TEXT
);

CREATE TABLE IF NOT EXISTS rescale_results (
    id SERIAL PRIMARY KEY,
    barcode_id INTEGER REFERENCES weighing_barcodes(id),
    operator VARCHAR(100) NOT NULL,
    action VARCHAR(50) NOT NULL,
    prev_status VARCHAR(30),
    next_status VARCHAR(30),
    reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS rule_configs (
    id SERIAL PRIMARY KEY,
    batch_no VARCHAR(50) NOT NULL UNIQUE,
    import_source VARCHAR(100),
    check_result VARCHAR(30) NOT NULL DEFAULT 'pending',
    error_count INTEGER DEFAULT 0,
    success_count INTEGER DEFAULT 0,
    snapshot_version VARCHAR(20) NOT NULL DEFAULT '1.0',
    weights_config TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS anomaly_records (
    id SERIAL PRIMARY KEY,
    code VARCHAR(50) NOT NULL UNIQUE,
    name VARCHAR(200) NOT NULL,
    responsible_person VARCHAR(100),
    status VARCHAR(30) NOT NULL DEFAULT 'open',
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS audit_logs (
    id SERIAL PRIMARY KEY,
    entity_type VARCHAR(50) NOT NULL,
    entity_id INTEGER NOT NULL,
    action VARCHAR(50) NOT NULL,
    prev_status VARCHAR(30),
    next_status VARCHAR(30),
    operator VARCHAR(100),
    reason TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
`

func InitDB(dbURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		return nil, fmt.Errorf("failed to open db: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping db: %w", err)
	}
	log.Println("Database connected successfully")
	return db, nil
}

func RunMigrations(db *sql.DB) error {
	_, err := db.Exec(SchemaSQL)
	if err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}
	log.Println("Migrations completed successfully")
	return nil
}
