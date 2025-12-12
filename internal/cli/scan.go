package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/sness23/fathom/internal/classifier"
	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
	"github.com/sness23/fathom/internal/scanner"
	"github.com/spf13/cobra"
)

var (
	scanClassify bool
)

var scanCmd = &cobra.Command{
	Use:   "scan",
	Short: "Scan configured paths for scientific data",
	Long: `Scan all configured paths for scientific data files.

This command will:
- Walk all directories specified in include_paths
- Identify scientific data files (MTZ, CIF, PDB, MRC, FASTA, etc.)
- Extract metadata and store in local index
- Optionally classify files into datasets`,
	RunE: runScan,
}

func init() {
	scanCmd.Flags().BoolVarP(&scanClassify, "classify", "c", true, "classify files into datasets after scanning")
}

func runScan(cmd *cobra.Command, args []string) error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\n\nRun 'fathom init' first", err)
	}

	if len(cfg.IncludePaths) == 0 {
		fmt.Println("No paths configured to scan.")
		fmt.Println("Use 'fathom config edit' to add paths.")
		return nil
	}

	// Open database
	database, err := db.Open()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer database.Close()

	fmt.Println("Starting scan...")
	fmt.Printf("Paths: %v\n", cfg.IncludePaths)
	fmt.Println()

	// Create scanner
	s := scanner.New(cfg, database)
	s.SetVerbose(verbose)

	// Progress display
	lastUpdate := time.Now()
	progressFn := func(p scanner.Progress) {
		// Update every 100ms
		if time.Since(lastUpdate) > 100*time.Millisecond {
			fmt.Printf("\rScanned: %d files, Indexed: %d files, Size: %s",
				p.FilesScanned, p.FilesIndexed, formatBytes(p.BytesIndexed))
			lastUpdate = time.Now()
		}
	}

	// Run scan
	result, err := s.Scan(progressFn)
	if err != nil {
		return fmt.Errorf("scan failed: %w", err)
	}

	// Clear progress line
	fmt.Print("\r                                                                    \r")

	// Print results
	fmt.Println("Scan complete!")
	fmt.Printf("  Files scanned: %d\n", result.FilesScanned)
	fmt.Printf("  Files indexed: %d\n", result.FilesIndexed)
	fmt.Printf("  Total size: %s\n", formatBytes(result.BytesIndexed))
	fmt.Printf("  Duration: %s\n", result.Duration.Round(time.Millisecond))

	if len(result.Errors) > 0 {
		fmt.Printf("  Errors: %d\n", len(result.Errors))
		if verbose {
			for _, e := range result.Errors {
				fmt.Printf("    - %v\n", e)
			}
		}
	}

	// Classify if requested
	if scanClassify && result.FilesIndexed > 0 {
		fmt.Println("\nClassifying datasets...")
		c := classifier.New(database)
		datasets, err := c.ClassifyAll()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Warning: classification failed: %v\n", err)
		} else {
			fmt.Printf("Found %d datasets:\n", len(datasets))
			for _, ds := range datasets {
				fmt.Printf("  - %s (%s)\n", ds.ID, ds.Technique)
				if verbose {
					fmt.Printf("    Files: %v\n", ds.FileCounts)
					fmt.Printf("    Tags: %v\n", ds.Tags)
				}
			}
		}
	}

	return nil
}

// formatBytes formats bytes as human-readable string
func formatBytes(bytes int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
		TB = GB * 1024
	)

	switch {
	case bytes >= TB:
		return fmt.Sprintf("%.2f TB", float64(bytes)/TB)
	case bytes >= GB:
		return fmt.Sprintf("%.2f GB", float64(bytes)/GB)
	case bytes >= MB:
		return fmt.Sprintf("%.2f MB", float64(bytes)/MB)
	case bytes >= KB:
		return fmt.Sprintf("%.2f KB", float64(bytes)/KB)
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}
