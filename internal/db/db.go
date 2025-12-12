package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sness23/fathom/internal/config"
)

// DB wraps the SQLite database connection
type DB struct {
	*sql.DB
}

const schema = `
CREATE TABLE IF NOT EXISTS files (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    path TEXT UNIQUE NOT NULL,
    hashed_path TEXT,
    size_bytes INTEGER,
    mtime INTEGER,
    ctime INTEGER,
    type TEXT,
    mime TEXT,
    project_hint TEXT,
    classification_id INTEGER,
    scanned_at INTEGER,
    FOREIGN KEY (classification_id) REFERENCES classifications(id)
);

CREATE TABLE IF NOT EXISTS classifications (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    level TEXT,
    label TEXT,
    confidence REAL,
    tags TEXT
);

CREATE TABLE IF NOT EXISTS scan_history (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    started_at INTEGER,
    completed_at INTEGER,
    files_scanned INTEGER,
    files_indexed INTEGER,
    bytes_indexed INTEGER
);

CREATE INDEX IF NOT EXISTS idx_files_type ON files(type);
CREATE INDEX IF NOT EXISTS idx_files_classification ON files(classification_id);
CREATE INDEX IF NOT EXISTS idx_files_project ON files(project_hint);
`

// Open opens the database, creating it if necessary
func Open() (*DB, error) {
	dbPath, err := config.DBPath()
	if err != nil {
		return nil, err
	}

	// Ensure directory exists
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath+"?_journal_mode=WAL&_busy_timeout=5000")
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Initialize schema
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to initialize schema: %w", err)
	}

	return &DB{db}, nil
}

// Stats returns database statistics
type Stats struct {
	TotalFiles      int64
	TotalBytes      int64
	FilesByType     map[string]int64
	LastScanTime    int64
	LastScanFiles   int64
	ClassifiedFiles int64
}

// GetStats returns current database statistics
func (db *DB) GetStats() (*Stats, error) {
	stats := &Stats{
		FilesByType: make(map[string]int64),
	}

	// Total files and bytes
	row := db.QueryRow("SELECT COUNT(*), COALESCE(SUM(size_bytes), 0) FROM files")
	if err := row.Scan(&stats.TotalFiles, &stats.TotalBytes); err != nil {
		return nil, fmt.Errorf("failed to get file stats: %w", err)
	}

	// Files by type
	rows, err := db.Query("SELECT type, COUNT(*) FROM files GROUP BY type")
	if err != nil {
		return nil, fmt.Errorf("failed to get type stats: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var fileType string
		var count int64
		if err := rows.Scan(&fileType, &count); err != nil {
			return nil, fmt.Errorf("failed to scan type stats: %w", err)
		}
		stats.FilesByType[fileType] = count
	}

	// Classified files
	row = db.QueryRow("SELECT COUNT(*) FROM files WHERE classification_id IS NOT NULL")
	if err := row.Scan(&stats.ClassifiedFiles); err != nil {
		return nil, fmt.Errorf("failed to get classified count: %w", err)
	}

	// Last scan
	row = db.QueryRow("SELECT COALESCE(completed_at, 0), COALESCE(files_indexed, 0) FROM scan_history ORDER BY id DESC LIMIT 1")
	row.Scan(&stats.LastScanTime, &stats.LastScanFiles)

	return stats, nil
}

// ClearFiles removes all files from the database
func (db *DB) ClearFiles() error {
	_, err := db.Exec("DELETE FROM files")
	return err
}
