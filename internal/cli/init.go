package cli

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
	"github.com/sness23/fathom/internal/config"
	"github.com/spf13/cobra"
)

var (
	initServerURL string
	initPaths     []string
	initNonInteractive bool
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize fathom agent",
	Long: `Initialize the fathom agent by creating configuration,
generating an agent ID, and setting up data directories.

This command will:
- Generate a unique agent ID
- Create configuration directory (~/.config/fathom/)
- Create data directory (~/.local/share/fathom/)
- Optionally configure paths to scan`,
	RunE: runInit,
}

func init() {
	initCmd.Flags().StringVar(&initServerURL, "server", "http://localhost:8080", "server URL")
	initCmd.Flags().StringArrayVarP(&initPaths, "path", "p", nil, "paths to scan (can be specified multiple times)")
	initCmd.Flags().BoolVar(&initNonInteractive, "non-interactive", false, "skip interactive prompts")
}

func runInit(cmd *cobra.Command, args []string) error {
	// Check if already initialized
	if config.Exists() {
		fmt.Println("Fathom is already initialized.")
		fmt.Print("Do you want to reinitialize? This will reset your configuration. [y/N]: ")

		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			fmt.Println("Initialization cancelled.")
			return nil
		}
	}

	fmt.Println("Initializing fathom agent...")

	// Create default config
	cfg := config.DefaultConfig()

	// Generate agent ID
	cfg.AgentID = "fthm-" + uuid.New().String()[:8]
	fmt.Printf("Generated agent ID: %s\n", cfg.AgentID)

	// Set server URL
	cfg.ServerURL = initServerURL

	// Handle paths
	if len(initPaths) > 0 {
		cfg.IncludePaths = initPaths
	} else if !initNonInteractive {
		// Interactive path selection
		paths, err := promptForPaths()
		if err != nil {
			return err
		}
		cfg.IncludePaths = paths
	}

	// Ensure data directories exist
	if err := config.EnsureDataDirs(); err != nil {
		return fmt.Errorf("failed to create data directories: %w", err)
	}

	// Save configuration
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save configuration: %w", err)
	}

	configPath, _ := config.ConfigPath()
	dataDir, _ := config.DataDir()

	fmt.Println("\nFathom initialized successfully!")
	fmt.Printf("  Config file: %s\n", configPath)
	fmt.Printf("  Data directory: %s\n", dataDir)
	fmt.Printf("  Agent ID: %s\n", cfg.AgentID)
	fmt.Printf("  Server URL: %s\n", cfg.ServerURL)

	if len(cfg.IncludePaths) > 0 {
		fmt.Println("  Paths to scan:")
		for _, p := range cfg.IncludePaths {
			fmt.Printf("    - %s\n", p)
		}
	} else {
		fmt.Println("\nNo paths configured. Use 'fathom config edit' to add paths to scan.")
	}

	fmt.Println("\nNext steps:")
	fmt.Println("  1. Edit configuration: fathom config edit")
	fmt.Println("  2. Run a scan: fathom scan")
	fmt.Println("  3. View status: fathom status")

	return nil
}

func promptForPaths() ([]string, error) {
	reader := bufio.NewReader(os.Stdin)
	var paths []string

	fmt.Println("\nEnter paths to scan (one per line, empty line to finish):")
	fmt.Println("Examples:")
	fmt.Println("  /data/crystallography")
	fmt.Println("  ~/projects/structural-biology")
	fmt.Println()

	for {
		fmt.Print("Path: ")
		line, err := reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSpace(line)
		if line == "" {
			break
		}

		// Expand ~ to home directory
		if strings.HasPrefix(line, "~/") {
			home, err := os.UserHomeDir()
			if err == nil {
				line = filepath.Join(home, line[2:])
			}
		}

		// Validate path exists
		if _, err := os.Stat(line); os.IsNotExist(err) {
			fmt.Printf("Warning: Path does not exist: %s\n", line)
			fmt.Print("Add anyway? [y/N]: ")
			response, _ := reader.ReadString('\n')
			response = strings.TrimSpace(strings.ToLower(response))
			if response != "y" && response != "yes" {
				continue
			}
		}

		paths = append(paths, line)
	}

	return paths, nil
}
