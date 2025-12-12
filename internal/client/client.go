package client

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/sness23/fathom/internal/config"
	"github.com/sness23/fathom/internal/crypto"
	"github.com/sness23/fathom/internal/report"
)

// Client handles communication with the fathom server
type Client struct {
	cfg        *config.Config
	httpClient *http.Client
	keyPair    *crypto.KeyPair
}

// ReportPayload is the encrypted payload sent to the server
type ReportPayload struct {
	AgentID   string `json:"agent_id"`
	Payload   string `json:"payload"`   // base64-encoded report JSON
	Signature string `json:"signature"` // base64-encoded signature
	PublicKey string `json:"public_key"`
}

// ServerResponse represents a response from the server
type ServerResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Error   string `json:"error,omitempty"`
}

// New creates a new Client
func New(cfg *config.Config) *Client {
	return &Client{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SendReport sends a report to the server
func (c *Client) SendReport(r *report.Report) error {
	// Load or generate keypair
	var err error
	if crypto.KeyPairExists() {
		c.keyPair, err = crypto.LoadKeyPair()
	} else {
		c.keyPair, err = crypto.GenerateKeyPair()
		if err != nil {
			return fmt.Errorf("failed to generate keypair: %w", err)
		}
		if err := c.keyPair.Save(); err != nil {
			return fmt.Errorf("failed to save keypair: %w", err)
		}
	}
	if err != nil {
		return fmt.Errorf("failed to load keypair: %w", err)
	}

	// Serialize report
	reportJSON, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to serialize report: %w", err)
	}

	// Sign the report
	signature := c.keyPair.SignatureBase64(reportJSON)

	// Create payload
	payload := ReportPayload{
		AgentID:   c.cfg.AgentID,
		Payload:   base64.StdEncoding.EncodeToString(reportJSON),
		Signature: signature,
		PublicKey: c.keyPair.PublicKeyHex(),
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize payload: %w", err)
	}

	// Send to server
	url := c.cfg.ServerURL + "/v1/reports"
	req, err := http.NewRequest("POST", url, bytes.NewReader(payloadJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Agent-Id", c.cfg.AgentID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var serverResp ServerResponse
		if json.Unmarshal(body, &serverResp) == nil && serverResp.Error != "" {
			return fmt.Errorf("server error (%d): %s", resp.StatusCode, serverResp.Error)
		}
		return fmt.Errorf("server error (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

// Ping checks if the server is reachable
func (c *Client) Ping() error {
	url := c.cfg.ServerURL + "/health"
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("server unreachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	return nil
}

// Register registers the agent with the server
func (c *Client) Register(token string) error {
	// Load or generate keypair
	var err error
	if crypto.KeyPairExists() {
		c.keyPair, err = crypto.LoadKeyPair()
	} else {
		c.keyPair, err = crypto.GenerateKeyPair()
		if err != nil {
			return fmt.Errorf("failed to generate keypair: %w", err)
		}
		if err := c.keyPair.Save(); err != nil {
			return fmt.Errorf("failed to save keypair: %w", err)
		}
	}
	if err != nil {
		return fmt.Errorf("failed to load keypair: %w", err)
	}

	// Create registration payload
	payload := map[string]string{
		"agent_id":   c.cfg.AgentID,
		"public_key": c.keyPair.PublicKeyHex(),
		"token":      token,
	}

	payloadJSON, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to serialize payload: %w", err)
	}

	url := c.cfg.ServerURL + "/v1/agents/register"
	req, err := http.NewRequest("POST", url, bytes.NewReader(payloadJSON))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("registration failed (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}
