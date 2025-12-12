package db

import (
	"fmt"
	"time"
)

// ScanRecord represents a scan in the history
type ScanRecord struct {
	ID           int64
	StartedAt    int64
	CompletedAt  int64
	FilesScanned int64
	FilesIndexed int64
	BytesIndexed int64
}

// StartScan creates a new scan record and returns its ID
func (db *DB) StartScan() (int64, error) {
	result, err := db.Exec(`
		INSERT INTO scan_history (started_at)
		VALUES (?)
	`, time.Now().Unix())

	if err != nil {
		return 0, fmt.Errorf("failed to start scan: %w", err)
	}

	return result.LastInsertId()
}

// CompleteScan updates a scan record with completion data
func (db *DB) CompleteScan(scanID int64, filesScanned, filesIndexed, bytesIndexed int64) error {
	_, err := db.Exec(`
		UPDATE scan_history
		SET completed_at = ?, files_scanned = ?, files_indexed = ?, bytes_indexed = ?
		WHERE id = ?
	`, time.Now().Unix(), filesScanned, filesIndexed, bytesIndexed, scanID)

	if err != nil {
		return fmt.Errorf("failed to complete scan: %w", err)
	}
	return nil
}

// GetLastScan returns the most recent scan record
func (db *DB) GetLastScan() (*ScanRecord, error) {
	row := db.QueryRow(`
		SELECT id, started_at, COALESCE(completed_at, 0), COALESCE(files_scanned, 0),
		       COALESCE(files_indexed, 0), COALESCE(bytes_indexed, 0)
		FROM scan_history
		ORDER BY id DESC
		LIMIT 1
	`)

	var s ScanRecord
	err := row.Scan(&s.ID, &s.StartedAt, &s.CompletedAt, &s.FilesScanned, &s.FilesIndexed, &s.BytesIndexed)
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// GetRecentScans returns the most recent N scans
func (db *DB) GetRecentScans(limit int) ([]*ScanRecord, error) {
	rows, err := db.Query(`
		SELECT id, started_at, COALESCE(completed_at, 0), COALESCE(files_scanned, 0),
		       COALESCE(files_indexed, 0), COALESCE(bytes_indexed, 0)
		FROM scan_history
		ORDER BY id DESC
		LIMIT ?
	`, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query scans: %w", err)
	}
	defer rows.Close()

	var scans []*ScanRecord
	for rows.Next() {
		var s ScanRecord
		if err := rows.Scan(&s.ID, &s.StartedAt, &s.CompletedAt, &s.FilesScanned, &s.FilesIndexed, &s.BytesIndexed); err != nil {
			return nil, fmt.Errorf("failed to scan record: %w", err)
		}
		scans = append(scans, &s)
	}
	return scans, nil
}
