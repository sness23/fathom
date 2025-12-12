package db

import (
	"encoding/json"
	"fmt"
)

// Classification represents a dataset classification
type Classification struct {
	ID         int64
	Level      string   // "file", "directory", "project"
	Label      string   // e.g., "xray_crystallography", "structure_factors"
	Confidence float64  // 0-1
	Tags       []string // extra tags/labels
}

// InsertClassification inserts a classification and returns its ID
func (db *DB) InsertClassification(c *Classification) (int64, error) {
	tagsJSON, err := json.Marshal(c.Tags)
	if err != nil {
		return 0, fmt.Errorf("failed to marshal tags: %w", err)
	}

	result, err := db.Exec(`
		INSERT INTO classifications (level, label, confidence, tags)
		VALUES (?, ?, ?, ?)
	`, c.Level, c.Label, c.Confidence, string(tagsJSON))

	if err != nil {
		return 0, fmt.Errorf("failed to insert classification: %w", err)
	}

	return result.LastInsertId()
}

// GetClassification retrieves a classification by ID
func (db *DB) GetClassification(id int64) (*Classification, error) {
	row := db.QueryRow(`
		SELECT id, level, label, confidence, tags
		FROM classifications WHERE id = ?
	`, id)

	var c Classification
	var tagsJSON string
	err := row.Scan(&c.ID, &c.Level, &c.Label, &c.Confidence, &tagsJSON)
	if err != nil {
		return nil, err
	}

	if tagsJSON != "" {
		if err := json.Unmarshal([]byte(tagsJSON), &c.Tags); err != nil {
			return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
		}
	}

	return &c, nil
}

// GetClassificationsByLabel retrieves all classifications with a given label
func (db *DB) GetClassificationsByLabel(label string) ([]*Classification, error) {
	rows, err := db.Query(`
		SELECT id, level, label, confidence, tags
		FROM classifications WHERE label = ?
	`, label)
	if err != nil {
		return nil, fmt.Errorf("failed to query classifications: %w", err)
	}
	defer rows.Close()

	var classifications []*Classification
	for rows.Next() {
		var c Classification
		var tagsJSON string
		if err := rows.Scan(&c.ID, &c.Level, &c.Label, &c.Confidence, &tagsJSON); err != nil {
			return nil, fmt.Errorf("failed to scan classification: %w", err)
		}
		if tagsJSON != "" {
			if err := json.Unmarshal([]byte(tagsJSON), &c.Tags); err != nil {
				return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
			}
		}
		classifications = append(classifications, &c)
	}
	return classifications, nil
}

// UpdateFileClassification updates the classification_id for a file
func (db *DB) UpdateFileClassification(fileID int64, classificationID int64) error {
	_, err := db.Exec("UPDATE files SET classification_id = ? WHERE id = ?", classificationID, fileID)
	if err != nil {
		return fmt.Errorf("failed to update file classification: %w", err)
	}
	return nil
}

// GetAllClassifications retrieves all classifications
func (db *DB) GetAllClassifications() ([]*Classification, error) {
	rows, err := db.Query("SELECT id, level, label, confidence, tags FROM classifications")
	if err != nil {
		return nil, fmt.Errorf("failed to query classifications: %w", err)
	}
	defer rows.Close()

	var classifications []*Classification
	for rows.Next() {
		var c Classification
		var tagsJSON string
		if err := rows.Scan(&c.ID, &c.Level, &c.Label, &c.Confidence, &tagsJSON); err != nil {
			return nil, fmt.Errorf("failed to scan classification: %w", err)
		}
		if tagsJSON != "" {
			if err := json.Unmarshal([]byte(tagsJSON), &c.Tags); err != nil {
				return nil, fmt.Errorf("failed to unmarshal tags: %w", err)
			}
		}
		classifications = append(classifications, &c)
	}
	return classifications, nil
}
