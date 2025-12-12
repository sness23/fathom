package db

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

// FileRecord represents a file in the database
type FileRecord struct {
	ID               int64
	Path             string
	HashedPath       string
	SizeBytes        int64
	Mtime            int64
	Ctime            int64
	Type             string
	Mime             string
	ProjectHint      string
	ClassificationID *int64
	ScannedAt        int64
}

// HashPath returns a SHA-256 hash of the path
func HashPath(path string) string {
	h := sha256.Sum256([]byte(path))
	return hex.EncodeToString(h[:])
}

// InsertFile inserts or updates a file record
func (db *DB) InsertFile(f *FileRecord) error {
	f.HashedPath = HashPath(f.Path)
	f.ScannedAt = time.Now().Unix()

	_, err := db.Exec(`
		INSERT INTO files (path, hashed_path, size_bytes, mtime, ctime, type, mime, project_hint, classification_id, scanned_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(path) DO UPDATE SET
			hashed_path = excluded.hashed_path,
			size_bytes = excluded.size_bytes,
			mtime = excluded.mtime,
			ctime = excluded.ctime,
			type = excluded.type,
			mime = excluded.mime,
			project_hint = excluded.project_hint,
			classification_id = excluded.classification_id,
			scanned_at = excluded.scanned_at
	`, f.Path, f.HashedPath, f.SizeBytes, f.Mtime, f.Ctime, f.Type, f.Mime, f.ProjectHint, f.ClassificationID, f.ScannedAt)

	if err != nil {
		return fmt.Errorf("failed to insert file: %w", err)
	}
	return nil
}

// GetFileByPath retrieves a file by its path
func (db *DB) GetFileByPath(path string) (*FileRecord, error) {
	row := db.QueryRow(`
		SELECT id, path, hashed_path, size_bytes, mtime, ctime, type, mime, project_hint, classification_id, scanned_at
		FROM files WHERE path = ?
	`, path)

	var f FileRecord
	err := row.Scan(&f.ID, &f.Path, &f.HashedPath, &f.SizeBytes, &f.Mtime, &f.Ctime, &f.Type, &f.Mime, &f.ProjectHint, &f.ClassificationID, &f.ScannedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

// GetFilesByType retrieves all files of a given type
func (db *DB) GetFilesByType(fileType string) ([]*FileRecord, error) {
	rows, err := db.Query(`
		SELECT id, path, hashed_path, size_bytes, mtime, ctime, type, mime, project_hint, classification_id, scanned_at
		FROM files WHERE type = ?
	`, fileType)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []*FileRecord
	for rows.Next() {
		var f FileRecord
		if err := rows.Scan(&f.ID, &f.Path, &f.HashedPath, &f.SizeBytes, &f.Mtime, &f.Ctime, &f.Type, &f.Mime, &f.ProjectHint, &f.ClassificationID, &f.ScannedAt); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, &f)
	}
	return files, nil
}

// GetAllFiles retrieves all files
func (db *DB) GetAllFiles() ([]*FileRecord, error) {
	rows, err := db.Query(`
		SELECT id, path, hashed_path, size_bytes, mtime, ctime, type, mime, project_hint, classification_id, scanned_at
		FROM files
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []*FileRecord
	for rows.Next() {
		var f FileRecord
		if err := rows.Scan(&f.ID, &f.Path, &f.HashedPath, &f.SizeBytes, &f.Mtime, &f.Ctime, &f.Type, &f.Mime, &f.ProjectHint, &f.ClassificationID, &f.ScannedAt); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, &f)
	}
	return files, nil
}

// GetFilesByProject retrieves all files for a project
func (db *DB) GetFilesByProject(project string) ([]*FileRecord, error) {
	rows, err := db.Query(`
		SELECT id, path, hashed_path, size_bytes, mtime, ctime, type, mime, project_hint, classification_id, scanned_at
		FROM files WHERE project_hint = ?
	`, project)
	if err != nil {
		return nil, fmt.Errorf("failed to query files: %w", err)
	}
	defer rows.Close()

	var files []*FileRecord
	for rows.Next() {
		var f FileRecord
		if err := rows.Scan(&f.ID, &f.Path, &f.HashedPath, &f.SizeBytes, &f.Mtime, &f.Ctime, &f.Type, &f.Mime, &f.ProjectHint, &f.ClassificationID, &f.ScannedAt); err != nil {
			return nil, fmt.Errorf("failed to scan file: %w", err)
		}
		files = append(files, &f)
	}
	return files, nil
}

// GetProjects returns all unique project hints
func (db *DB) GetProjects() ([]string, error) {
	rows, err := db.Query("SELECT DISTINCT project_hint FROM files WHERE project_hint IS NOT NULL AND project_hint != ''")
	if err != nil {
		return nil, fmt.Errorf("failed to query projects: %w", err)
	}
	defer rows.Close()

	var projects []string
	for rows.Next() {
		var project string
		if err := rows.Scan(&project); err != nil {
			return nil, fmt.Errorf("failed to scan project: %w", err)
		}
		projects = append(projects, project)
	}
	return projects, nil
}

// DeleteStaleFiles removes files not scanned since the given time
func (db *DB) DeleteStaleFiles(since int64) (int64, error) {
	result, err := db.Exec("DELETE FROM files WHERE scanned_at < ?", since)
	if err != nil {
		return 0, fmt.Errorf("failed to delete stale files: %w", err)
	}
	return result.RowsAffected()
}
