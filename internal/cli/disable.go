package cli

import (
	"fmt"

	"github.com/sness23/fathom/internal/config"
	"github.com/spf13/cobra"
)

var disableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable scheduled scans",
	Long: `Disable the fathom agent's scheduled scanning.

This will:
- Set schedule.enabled to false in configuration
- Note: If using systemd, also run: systemctl --user stop fathom-agent`,
	RunE: runDisable,
}

func runDisable(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	if !cfg.Schedule.Enabled {
		fmt.Println("Scheduled scanning is already disabled.")
		return nil
	}

	cfg.Schedule.Enabled = false
	if err := cfg.Save(); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	fmt.Println("Scheduled scanning has been disabled.")
	fmt.Println("\nIf you're running fathom-agent as a systemd service, also run:")
	fmt.Println("  systemctl --user stop fathom-agent")
	fmt.Println("  systemctl --user disable fathom-agent")

	return nil
}
