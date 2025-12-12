package cli

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show fathom status and statistics",
	Long: `Display the current status of the fathom agent including:
- Configuration details
- Index statistics
- Last scan information
- File type breakdown`,
	RunE: runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	// Check if initialized
	if !config.Exists() {
		fmt.Println("Fathom is not initialized.")
		fmt.Println("Run 'fathom init' to get started.")
		return nil
	}

	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	fmt.Println("=== Fathom Status ===\n")

	// Configuration
	fmt.Println("Configuration:")
	fmt.Printf("  Agent ID: %s\n", cfg.AgentID)
	fmt.Printf("  Server URL: %s\n", cfg.ServerURL)
	fmt.Printf("  Max index size: %d GB\n", cfg.MaxIndexSizeGB)
	fmt.Printf("  Send paths: %v\n", cfg.SendPaths)
	fmt.Printf("  Send path hashes: %v\n", cfg.SendPathHashes)

	// Schedule
	fmt.Println("\nSchedule:")
	if cfg.Schedule.Enabled {
		fmt.Printf("  Status: Enabled\n")
		fmt.Printf("  Cron: %s\n", cfg.Schedule.Cron)
	} else {
		fmt.Printf("  Status: Disabled\n")
	}

	// Paths
	fmt.Println("\nInclude Paths:")
	if len(cfg.IncludePaths) == 0 {
		fmt.Println("  (none configured)")
	} else {
		for _, p := range cfg.IncludePaths {
			fmt.Printf("  - %s\n", p)
		}
	}

	// Try to get database stats
	database, err := db.Open()
	if err != nil {
		fmt.Println("\nIndex: Not available (database error)")
		return nil
	}
	defer database.Close()

	stats, err := database.GetStats()
	if err != nil {
		fmt.Println("\nIndex: Error getting statistics")
		return nil
	}

	// Index statistics
	fmt.Println("\nIndex Statistics:")
	fmt.Printf("  Total files: %d\n", stats.TotalFiles)
	fmt.Printf("  Total size: %s\n", formatBytes(stats.TotalBytes))
	fmt.Printf("  Classified: %d\n", stats.ClassifiedFiles)

	// File type breakdown
	if len(stats.FilesByType) > 0 {
		fmt.Println("\nFile Types:")
		for ftype, count := range stats.FilesByType {
			fmt.Printf("  %-10s %d files\n", ftype+":", count)
		}
	}

	// Last scan info
	scan, err := database.GetLastScan()
	if err != nil && err != sql.ErrNoRows {
		// No scans yet, that's fine
	} else if scan != nil && scan.CompletedAt > 0 {
		fmt.Println("\nLast Scan:")
		fmt.Printf("  Time: %s\n", time.Unix(scan.CompletedAt, 0).Format(time.RFC1123))
		fmt.Printf("  Files scanned: %d\n", scan.FilesScanned)
		fmt.Printf("  Files indexed: %d\n", scan.FilesIndexed)
		fmt.Printf("  Bytes indexed: %s\n", formatBytes(scan.BytesIndexed))
	} else {
		fmt.Println("\nLast Scan: Never")
	}

	// Projects
	projects, err := database.GetProjects()
	if err == nil && len(projects) > 0 {
		fmt.Println("\nProjects:")
		for _, p := range projects {
			files, _ := database.GetFilesByProject(p)
			fmt.Printf("  - %s (%d files)\n", p, len(files))
		}
	}

	return nil
}
