package main

import (
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"
)

// ReportPayload is the payload received from agents
type ReportPayload struct {
	AgentID   string `json:"agent_id"`
	Payload   string `json:"payload"`
	Signature string `json:"signature"`
	PublicKey string `json:"public_key"`
}

// Report represents the decoded report
type Report struct {
	AgentID      string      `json:"agent_id"`
	AgentVersion string      `json:"agent_version"`
	HostnameHash string      `json:"hostname_hash"`
	OS           string      `json:"os"`
	OSRelease    string      `json:"os_release"`
	GeneratedAt  string      `json:"generated_at"`
	ScanSummary  ScanSummary `json:"scan_summary"`
	Datasets     []Dataset   `json:"datasets"`
}

type ScanSummary struct {
	DirectoriesScanned int64 `json:"directories_scanned"`
	FilesTotal         int64 `json:"files_total"`
	FilesIndexed       int64 `json:"files_indexed"`
	TotalBytesIndexed  int64 `json:"total_bytes_indexed"`
}

type Dataset struct {
	DatasetID  string           `json:"dataset_id"`
	FileCounts map[string]int64 `json:"file_counts"`
	Techniques []string         `json:"techniques"`
	Tags       []string         `json:"tags"`
	TotalBytes int64            `json:"total_bytes"`
}

// Server is the mock fathom server
type Server struct {
	mu      sync.Mutex
	reports []ReceivedReport
	agents  map[string]AgentInfo
}

type ReceivedReport struct {
	ReceivedAt time.Time
	AgentID    string
	Report     *Report
}

type AgentInfo struct {
	AgentID      string
	PublicKey    string
	RegisteredAt time.Time
	LastReport   time.Time
}

var (
	port    = flag.Int("port", 8080, "port to listen on")
	verbose = flag.Bool("verbose", false, "verbose output")
)

func main() {
	flag.Parse()

	server := &Server{
		agents: make(map[string]AgentInfo),
	}

	mux := http.NewServeMux()

	// Health check
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Agent registration
	mux.HandleFunc("/v1/agents/register", server.handleRegister)

	// Report submission
	mux.HandleFunc("/v1/reports", server.handleReport)

	// List reports (admin)
	mux.HandleFunc("/v1/admin/reports", server.handleListReports)

	// List agents (admin)
	mux.HandleFunc("/v1/admin/agents", server.handleListAgents)

	addr := fmt.Sprintf(":%d", *port)
	log.Printf("Starting fathom test server on %s", addr)
	log.Printf("Endpoints:")
	log.Printf("  POST /v1/agents/register - Register an agent")
	log.Printf("  POST /v1/reports         - Submit a report")
	log.Printf("  GET  /v1/admin/reports   - List all reports")
	log.Printf("  GET  /v1/admin/agents    - List all agents")
	log.Printf("  GET  /health             - Health check")

	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	var payload struct {
		AgentID   string `json:"agent_id"`
		PublicKey string `json:"public_key"`
		Token     string `json:"token"`
	}

	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	s.agents[payload.AgentID] = AgentInfo{
		AgentID:      payload.AgentID,
		PublicKey:    payload.PublicKey,
		RegisteredAt: time.Now(),
	}
	s.mu.Unlock()

	log.Printf("Registered agent: %s", payload.AgentID)

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success":  true,
		"agent_id": payload.AgentID,
		"message":  "Agent registered successfully",
	})
}

func (s *Server) handleReport(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read body", http.StatusBadRequest)
		return
	}

	var payload ReportPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// Decode the report
	reportData, err := base64.StdEncoding.DecodeString(payload.Payload)
	if err != nil {
		http.Error(w, "invalid payload encoding", http.StatusBadRequest)
		return
	}

	var report Report
	if err := json.Unmarshal(reportData, &report); err != nil {
		http.Error(w, "invalid report JSON", http.StatusBadRequest)
		return
	}

	// Store the report
	s.mu.Lock()
	s.reports = append(s.reports, ReceivedReport{
		ReceivedAt: time.Now(),
		AgentID:    payload.AgentID,
		Report:     &report,
	})

	// Update agent last report time
	if agent, ok := s.agents[payload.AgentID]; ok {
		agent.LastReport = time.Now()
		s.agents[payload.AgentID] = agent
	}
	s.mu.Unlock()

	log.Printf("Received report from agent: %s", payload.AgentID)

	if *verbose {
		fmt.Println("\n=== Report Details ===")
		fmt.Printf("Agent: %s (v%s)\n", report.AgentID, report.AgentVersion)
		fmt.Printf("Generated: %s\n", report.GeneratedAt)
		fmt.Printf("Files indexed: %d\n", report.ScanSummary.FilesIndexed)
		fmt.Printf("Total size: %d bytes\n", report.ScanSummary.TotalBytesIndexed)
		fmt.Printf("Datasets: %d\n", len(report.Datasets))
		for _, ds := range report.Datasets {
			fmt.Printf("  - %s: %v %v\n", ds.DatasetID, ds.Techniques, ds.Tags)
		}
		fmt.Println("=====================")
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"success": true,
		"message": "Report received successfully",
	})
}

func (s *Server) handleListReports(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	reports := make([]map[string]interface{}, len(s.reports))
	for i, rr := range s.reports {
		reports[i] = map[string]interface{}{
			"received_at":    rr.ReceivedAt.Format(time.RFC3339),
			"agent_id":       rr.AgentID,
			"agent_version":  rr.Report.AgentVersion,
			"generated_at":   rr.Report.GeneratedAt,
			"files_indexed":  rr.Report.ScanSummary.FilesIndexed,
			"bytes_indexed":  rr.Report.ScanSummary.TotalBytesIndexed,
			"dataset_count":  len(rr.Report.Datasets),
		}
	}
	s.mu.Unlock()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":   len(reports),
		"reports": reports,
	})
}

func (s *Server) handleListAgents(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.Lock()
	agents := make([]map[string]interface{}, 0, len(s.agents))
	for _, agent := range s.agents {
		agents = append(agents, map[string]interface{}{
			"agent_id":      agent.AgentID,
			"registered_at": agent.RegisteredAt.Format(time.RFC3339),
			"last_report":   agent.LastReport.Format(time.RFC3339),
		})
	}
	s.mu.Unlock()

	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":  len(agents),
		"agents": agents,
	})
}

func init() {
	// Set up logging
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
}
