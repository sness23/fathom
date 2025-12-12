package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/sness23/fathom/internal/classifier"
	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
)

// Report represents the full report sent to the server
type Report struct {
	AgentID      string       `json:"agent_id"`
	AgentVersion string       `json:"agent_version"`
	HostnameHash string       `json:"hostname_hash"`
	OS           string       `json:"os"`
	OSRelease    string       `json:"os_release"`
	GeneratedAt  string       `json:"generated_at"`
	ScanSummary  ScanSummary  `json:"scan_summary"`
	Datasets     []Dataset    `json:"datasets"`
	Policy       ReportPolicy `json:"policy"`
}

// ScanSummary contains aggregate scan statistics
type ScanSummary struct {
	DirectoriesScanned int64 `json:"directories_scanned"`
	FilesTotal         int64 `json:"files_total"`
	FilesIndexed       int64 `json:"files_indexed"`
	TotalBytesIndexed  int64 `json:"total_bytes_indexed"`
}

// Dataset represents a classified dataset in the report
type Dataset struct {
	DatasetID          string           `json:"dataset_id"`
	PathHash           string           `json:"path_hash,omitempty"`
	EstimatedProject   string           `json:"estimated_project_name,omitempty"`
	FileCounts         map[string]int64 `json:"file_counts"`
	Techniques         []string         `json:"techniques"`
	Tags               []string         `json:"tags"`
	TotalBytes         int64            `json:"total_bytes"`
	ApproxDateRange    *DateRange       `json:"approx_date_range,omitempty"`
}

// DateRange represents a date range
type DateRange struct {
	FirstSeen    string `json:"first_seen"`
	LastModified string `json:"last_modified"`
}

// ReportPolicy contains privacy settings
type ReportPolicy struct {
	SendPaths      bool   `json:"send_paths"`
	SendPathHashes bool   `json:"send_path_hashes"`
	MaxDetailLevel string `json:"max_detail_level"`
}

// Builder creates reports from the database
type Builder struct {
	cfg      *config.Config
	database *db.DB
}

// NewBuilder creates a new report builder
func NewBuilder(cfg *config.Config, database *db.DB) *Builder {
	return &Builder{
		cfg:      cfg,
		database: database,
	}
}

// Generate creates a new report
func (b *Builder) Generate() (*Report, error) {
	// Get hostname hash
	hostname, _ := os.Hostname()
	hostnameHash := hashString(hostname)

	// Get OS info
	osRelease := getOSRelease()

	// Get stats
	stats, err := b.database.GetStats()
	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	// Classify datasets
	c := classifier.New(b.database)
	classifiedDatasets, err := c.ClassifyAll()
	if err != nil {
		return nil, fmt.Errorf("failed to classify: %w", err)
	}

	// Build datasets for report
	datasets := make([]Dataset, 0, len(classifiedDatasets))
	for _, cd := range classifiedDatasets {
		ds := Dataset{
			DatasetID:  cd.ID,
			FileCounts: cd.FileCounts,
			Techniques: []string{cd.Technique},
			Tags:       cd.Tags,
			TotalBytes: cd.TotalBytes,
		}

		// Apply privacy policy
		if b.cfg.SendPathHashes {
			ds.PathHash = hashString(cd.ProjectHint)
		}
		if b.cfg.SendPaths {
			ds.EstimatedProject = cd.ProjectHint
		}

		// Get date range from files
		ds.ApproxDateRange = b.getDateRange(cd.FileIDs)

		datasets = append(datasets, ds)
	}

	report := &Report{
		AgentID:      b.cfg.AgentID,
		AgentVersion: "0.1.0",
		HostnameHash: hostnameHash,
		OS:           runtime.GOOS,
		OSRelease:    osRelease,
		GeneratedAt:  time.Now().UTC().Format(time.RFC3339),
		ScanSummary: ScanSummary{
			DirectoriesScanned: countDirectories(b.cfg.IncludePaths),
			FilesTotal:         stats.TotalFiles,
			FilesIndexed:       stats.TotalFiles,
			TotalBytesIndexed:  stats.TotalBytes,
		},
		Datasets: datasets,
		Policy: ReportPolicy{
			SendPaths:      b.cfg.SendPaths,
			SendPathHashes: b.cfg.SendPathHashes,
			MaxDetailLevel: "high_level_only",
		},
	}

	return report, nil
}

// Save saves a report to the reports directory
func (b *Builder) Save(report *Report) (string, error) {
	reportsDir, err := config.ReportsDir()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(reportsDir, 0700); err != nil {
		return "", fmt.Errorf("failed to create reports directory: %w", err)
	}

	filename := fmt.Sprintf("report-%s.json", time.Now().Format("2006-01-02-150405"))
	path := filepath.Join(reportsDir, filename)

	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal report: %w", err)
	}

	if err := os.WriteFile(path, data, 0600); err != nil {
		return "", fmt.Errorf("failed to write report: %w", err)
	}

	return path, nil
}

// LoadLatest loads the most recent report
func LoadLatest() (*Report, string, error) {
	reportsDir, err := config.ReportsDir()
	if err != nil {
		return nil, "", err
	}

	entries, err := os.ReadDir(reportsDir)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read reports directory: %w", err)
	}

	var latestPath string
	var latestTime time.Time

	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}

		info, err := entry.Info()
		if err != nil {
			continue
		}

		if info.ModTime().After(latestTime) {
			latestTime = info.ModTime()
			latestPath = filepath.Join(reportsDir, entry.Name())
		}
	}

	if latestPath == "" {
		return nil, "", fmt.Errorf("no reports found")
	}

	data, err := os.ReadFile(latestPath)
	if err != nil {
		return nil, "", fmt.Errorf("failed to read report: %w", err)
	}

	var report Report
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, "", fmt.Errorf("failed to parse report: %w", err)
	}

	return &report, latestPath, nil
}

// getDateRange gets the date range for a set of files
func (b *Builder) getDateRange(fileIDs []int64) *DateRange {
	if len(fileIDs) == 0 {
		return nil
	}

	files, err := b.database.GetAllFiles()
	if err != nil {
		return nil
	}

	var minTime, maxTime int64
	for _, f := range files {
		for _, id := range fileIDs {
			if f.ID == id {
				if minTime == 0 || f.Mtime < minTime {
					minTime = f.Mtime
				}
				if f.Mtime > maxTime {
					maxTime = f.Mtime
				}
			}
		}
	}

	if minTime == 0 {
		return nil
	}

	return &DateRange{
		FirstSeen:    time.Unix(minTime, 0).Format("2006-01-02"),
		LastModified: time.Unix(maxTime, 0).Format("2006-01-02"),
	}
}

// hashString returns SHA-256 hash of a string
func hashString(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:16]) // truncate for brevity
}

// getOSRelease tries to get OS release info
func getOSRelease() string {
	// Try to read /etc/os-release on Linux
	if runtime.GOOS == "linux" {
		data, err := os.ReadFile("/etc/os-release")
		if err == nil {
			// Parse PRETTY_NAME
			lines := string(data)
			for _, line := range filepath.SplitList(lines) {
				if len(line) > 12 && line[:12] == "PRETTY_NAME=" {
					return line[13 : len(line)-1]
				}
			}
		}
	}
	return runtime.GOOS + "/" + runtime.GOARCH
}

// countDirectories counts directories in paths
func countDirectories(paths []string) int64 {
	var count int64
	for _, p := range paths {
		filepath.Walk(p, func(path string, info os.FileInfo, err error) error {
			if err == nil && info.IsDir() {
				count++
			}
			return nil
		})
	}
	return count
}
