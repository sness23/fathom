package scanner

import (
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
)

// Scanner handles file discovery and indexing
type Scanner struct {
	cfg     *config.Config
	db      *db.DB
	walker  *Walker
	verbose bool
}

// ScanResult holds the results of a scan
type ScanResult struct {
	FilesScanned int64
	FilesIndexed int64
	BytesIndexed int64
	Duration     time.Duration
	Errors       []error
}

// Progress tracks scan progress
type Progress struct {
	FilesScanned int64
	FilesIndexed int64
	BytesIndexed int64
	CurrentFile  string
}

// ProgressFunc is called with scan progress updates
type ProgressFunc func(Progress)

// New creates a new Scanner
func New(cfg *config.Config, database *db.DB) *Scanner {
	return &Scanner{
		cfg:    cfg,
		db:     database,
		walker: NewWalker(cfg.IncludePaths, cfg.ExcludePatterns),
	}
}

// SetVerbose enables verbose output
func (s *Scanner) SetVerbose(v bool) {
	s.verbose = v
}

// Scan performs a full scan of configured paths
func (s *Scanner) Scan(progressFn ProgressFunc) (*ScanResult, error) {
	startTime := time.Now()

	// Start scan record
	scanID, err := s.db.StartScan()
	if err != nil {
		return nil, fmt.Errorf("failed to start scan: %w", err)
	}

	// Track scan start time for stale file detection
	scanStartTime := time.Now().Unix()

	result := &ScanResult{}
	var mu sync.Mutex
	var errors []error

	// Process files
	err = s.walker.Walk(func(path string, info os.FileInfo) error {
		atomic.AddInt64(&result.FilesScanned, 1)

		// Extract metadata
		meta, err := ExtractMetadata(path, info)
		if err != nil {
			mu.Lock()
			errors = append(errors, fmt.Errorf("%s: %w", path, err))
			mu.Unlock()
			return nil // Continue scanning
		}

		// Only index scientific files
		if isScientificType(meta.Type) {
			// Insert into database
			record := &db.FileRecord{
				Path:        meta.Path,
				SizeBytes:   meta.SizeBytes,
				Mtime:       meta.Mtime,
				Ctime:       meta.Ctime,
				Type:        meta.Type,
				Mime:        meta.Mime,
				ProjectHint: meta.ProjectHint,
			}

			if err := s.db.InsertFile(record); err != nil {
				mu.Lock()
				errors = append(errors, fmt.Errorf("insert %s: %w", path, err))
				mu.Unlock()
				return nil
			}

			atomic.AddInt64(&result.FilesIndexed, 1)
			atomic.AddInt64(&result.BytesIndexed, meta.SizeBytes)
		}

		// Report progress
		if progressFn != nil {
			progressFn(Progress{
				FilesScanned: atomic.LoadInt64(&result.FilesScanned),
				FilesIndexed: atomic.LoadInt64(&result.FilesIndexed),
				BytesIndexed: atomic.LoadInt64(&result.BytesIndexed),
				CurrentFile:  path,
			})
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("scan failed: %w", err)
	}

	// Remove stale files (not seen in this scan)
	staleRemoved, _ := s.db.DeleteStaleFiles(scanStartTime)
	if s.verbose && staleRemoved > 0 {
		fmt.Printf("Removed %d stale files from index\n", staleRemoved)
	}

	// Complete scan record
	if err := s.db.CompleteScan(scanID, result.FilesScanned, result.FilesIndexed, result.BytesIndexed); err != nil {
		return nil, fmt.Errorf("failed to complete scan: %w", err)
	}

	result.Duration = time.Since(startTime)
	result.Errors = errors

	return result, nil
}

// isScientificType returns true if the file type is a scientific data format
func isScientificType(fileType string) bool {
	switch fileType {
	case TypeMTZ, TypeCIF, TypePDB, TypeMRC, TypeSTAR, TypeFASTA, TypeFASTQ, TypeHDF5, TypeNotebook:
		return true
	default:
		return false
	}
}

// QuickScan performs a fast scan without updating the database (for counting)
func (s *Scanner) QuickScan() (int64, int64, error) {
	var totalFiles, scientificFiles int64

	err := s.walker.Walk(func(path string, info os.FileInfo) error {
		totalFiles++

		meta, err := ExtractMetadata(path, info)
		if err != nil {
			return nil
		}

		if isScientificType(meta.Type) {
			scientificFiles++
		}
		return nil
	})

	return totalFiles, scientificFiles, err
}
