package cli

import (
	"encoding/json"
	"fmt"

	"github.com/sness23/fathom/internal/client"
	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
	"github.com/sness23/fathom/internal/report"
	"github.com/spf13/cobra"
)

var reportCmd = &cobra.Command{
	Use:   "report",
	Short: "Manage reports",
	Long:  `Generate, view, and send reports.`,
}

var reportGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Generate a new report from the current index",
	RunE:  runReportGenerate,
}

var reportShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Display the latest report",
	RunE:  runReportShow,
}

var reportSendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send the latest report to the server",
	RunE:  runReportSend,
}

var reportListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all saved reports",
	RunE:  runReportList,
}

var (
	reportShowRaw bool
)

func init() {
	reportCmd.AddCommand(reportGenerateCmd)
	reportCmd.AddCommand(reportShowCmd)
	reportCmd.AddCommand(reportSendCmd)
	reportCmd.AddCommand(reportListCmd)

	reportShowCmd.Flags().BoolVar(&reportShowRaw, "raw", false, "show raw JSON")
}

func runReportGenerate(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	database, err := db.Open()
	if err != nil {
		return fmt.Errorf("failed to open database: %w", err)
	}
	defer database.Close()

	fmt.Println("Generating report...")

	builder := report.NewBuilder(cfg, database)
	r, err := builder.Generate()
	if err != nil {
		return fmt.Errorf("failed to generate report: %w", err)
	}

	path, err := builder.Save(r)
	if err != nil {
		return fmt.Errorf("failed to save report: %w", err)
	}

	fmt.Printf("Report generated: %s\n", path)
	fmt.Printf("  Agent ID: %s\n", r.AgentID)
	fmt.Printf("  Files indexed: %d\n", r.ScanSummary.FilesIndexed)
	fmt.Printf("  Total size: %s\n", formatBytes(r.ScanSummary.TotalBytesIndexed))
	fmt.Printf("  Datasets: %d\n", len(r.Datasets))

	return nil
}

func runReportShow(cmd *cobra.Command, args []string) error {
	r, path, err := report.LoadLatest()
	if err != nil {
		return fmt.Errorf("failed to load report: %w", err)
	}

	if reportShowRaw {
		data, _ := json.MarshalIndent(r, "", "  ")
		fmt.Println(string(data))
		return nil
	}

	fmt.Printf("Report: %s\n", path)
	fmt.Printf("Generated: %s\n\n", r.GeneratedAt)

	fmt.Println("=== Summary ===")
	fmt.Printf("  Agent ID: %s\n", r.AgentID)
	fmt.Printf("  Agent Version: %s\n", r.AgentVersion)
	fmt.Printf("  OS: %s (%s)\n", r.OS, r.OSRelease)
	fmt.Printf("  Files indexed: %d\n", r.ScanSummary.FilesIndexed)
	fmt.Printf("  Total size: %s\n", formatBytes(r.ScanSummary.TotalBytesIndexed))

	fmt.Println("\n=== Datasets ===")
	if len(r.Datasets) == 0 {
		fmt.Println("  (no datasets)")
	} else {
		for _, ds := range r.Datasets {
			fmt.Printf("\n  %s\n", ds.DatasetID)
			fmt.Printf("    Technique: %v\n", ds.Techniques)
			fmt.Printf("    Tags: %v\n", ds.Tags)
			fmt.Printf("    Size: %s\n", formatBytes(ds.TotalBytes))
			fmt.Printf("    Files: %v\n", ds.FileCounts)
			if ds.ApproxDateRange != nil {
				fmt.Printf("    Date range: %s to %s\n", ds.ApproxDateRange.FirstSeen, ds.ApproxDateRange.LastModified)
			}
		}
	}

	fmt.Println("\n=== Privacy Policy ===")
	fmt.Printf("  Send paths: %v\n", r.Policy.SendPaths)
	fmt.Printf("  Send path hashes: %v\n", r.Policy.SendPathHashes)
	fmt.Printf("  Detail level: %s\n", r.Policy.MaxDetailLevel)

	return nil
}

func runReportSend(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	r, path, err := report.LoadLatest()
	if err != nil {
		return fmt.Errorf("failed to load report: %w\n\nRun 'fathom report generate' first", err)
	}

	fmt.Printf("Sending report: %s\n", path)
	fmt.Printf("  To: %s\n", cfg.ServerURL)

	c := client.New(cfg)
	if err := c.SendReport(r); err != nil {
		return fmt.Errorf("failed to send report: %w", err)
	}

	fmt.Println("Report sent successfully!")
	return nil
}

func runReportList(cmd *cobra.Command, args []string) error {
	reportsDir, err := config.ReportsDir()
	if err != nil {
		return err
	}

	fmt.Printf("Reports directory: %s\n\n", reportsDir)

	// List reports using Glob
	entries, err := config.GlobReports()
	if err != nil {
		return fmt.Errorf("failed to list reports: %w", err)
	}

	if len(entries) == 0 {
		fmt.Println("No reports found.")
		fmt.Println("Run 'fathom report generate' to create one.")
		return nil
	}

	for _, e := range entries {
		fmt.Printf("  - %s\n", e)
	}

	return nil
}
