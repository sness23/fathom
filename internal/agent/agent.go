package agent

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robfig/cron/v3"
	"github.com/sness23/fathom/internal/classifier"
	"github.com/sness23/fathom/internal/client"
	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/db"
	"github.com/sness23/fathom/internal/report"
	"github.com/sness23/fathom/internal/scanner"
)

// Agent represents the fathom daemon
type Agent struct {
	cfg      *config.Config
	database *db.DB
	cron     *cron.Cron
	logger   *log.Logger
}

// New creates a new Agent
func New() (*Agent, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}

	database, err := db.Open()
	if err != nil {
		return nil, err
	}

	logger := log.New(os.Stdout, "[fathom-agent] ", log.LstdFlags)

	return &Agent{
		cfg:      cfg,
		database: database,
		logger:   logger,
	}, nil
}

// Run starts the agent daemon
func (a *Agent) Run() error {
	a.logger.Printf("Starting fathom agent (ID: %s)", a.cfg.AgentID)

	if !a.cfg.Schedule.Enabled {
		a.logger.Println("Scheduled scans are disabled")
		a.logger.Println("Enable with: schedule.enabled = true in config")
	}

	// Set up cron scheduler
	a.cron = cron.New(cron.WithLogger(cron.VerbosePrintfLogger(a.logger)))

	if a.cfg.Schedule.Enabled {
		a.logger.Printf("Setting up scan schedule: %s", a.cfg.Schedule.Cron)

		_, err := a.cron.AddFunc(a.cfg.Schedule.Cron, func() {
			a.runScheduledScan()
		})
		if err != nil {
			return err
		}

		a.cron.Start()
	}

	// Wait for shutdown signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	a.logger.Println("Agent running. Press Ctrl+C to stop.")

	<-sigChan

	a.logger.Println("Shutting down...")
	a.Shutdown()

	return nil
}

// RunOnce runs a single scan and report cycle
func (a *Agent) RunOnce() error {
	a.logger.Printf("Running scan (Agent ID: %s)", a.cfg.AgentID)
	return a.runScheduledScan()
}

// runScheduledScan performs a scan, classification, report generation, and sending
func (a *Agent) runScheduledScan() error {
	startTime := time.Now()
	a.logger.Println("Starting scheduled scan...")

	// Run scan
	s := scanner.New(a.cfg, a.database)
	result, err := s.Scan(nil)
	if err != nil {
		a.logger.Printf("Scan failed: %v", err)
		return err
	}

	a.logger.Printf("Scan complete: %d files indexed (%d scanned) in %s",
		result.FilesIndexed, result.FilesScanned, result.Duration)

	// Classify
	a.logger.Println("Classifying datasets...")
	c := classifier.New(a.database)
	datasets, err := c.ClassifyAll()
	if err != nil {
		a.logger.Printf("Classification failed: %v", err)
	} else {
		a.logger.Printf("Found %d datasets", len(datasets))
	}

	// Generate report
	a.logger.Println("Generating report...")
	builder := report.NewBuilder(a.cfg, a.database)
	r, err := builder.Generate()
	if err != nil {
		a.logger.Printf("Report generation failed: %v", err)
		return err
	}

	// Save report
	path, err := builder.Save(r)
	if err != nil {
		a.logger.Printf("Report save failed: %v", err)
		return err
	}
	a.logger.Printf("Report saved: %s", path)

	// Send report
	a.logger.Printf("Sending report to %s...", a.cfg.ServerURL)
	cl := client.New(a.cfg)
	if err := cl.SendReport(r); err != nil {
		a.logger.Printf("Report send failed: %v", err)
		return err
	}

	a.logger.Printf("Report sent successfully (took %s)", time.Since(startTime))
	return nil
}

// Shutdown gracefully stops the agent
func (a *Agent) Shutdown() {
	if a.cron != nil {
		a.cron.Stop()
	}
	if a.database != nil {
		a.database.Close()
	}
}
