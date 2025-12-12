package cli

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/sness23/fathom/internal/config"
	"github.com/spf13/cobra"
)

var (
	uninstallForce    bool
	uninstallKeepData bool
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Remove fathom configuration and data",
	Long: `Uninstall fathom by removing configuration and data directories.

This will:
- Remove ~/.config/fathom/ (configuration)
- Remove ~/.local/share/fathom/ (database, reports, keys)

Note: This does not remove the fathom binary itself.
To fully uninstall, also delete the binary from your PATH.`,
	RunE: runUninstall,
}

func init() {
	uninstallCmd.Flags().BoolVarP(&uninstallForce, "force", "f", false, "skip confirmation prompt")
	uninstallCmd.Flags().BoolVar(&uninstallKeepData, "keep-data", false, "keep data directory (only remove config)")
}

func runUninstall(cmd *cobra.Command, args []string) error {
	configDir, _ := config.ConfigDir()
	dataDir, _ := config.DataDir()

	fmt.Println("This will remove the following directories:")
	fmt.Printf("  - %s (configuration)\n", configDir)
	if !uninstallKeepData {
		fmt.Printf("  - %s (database, reports, keys)\n", dataDir)
	}
	fmt.Println()

	if !uninstallForce {
		fmt.Print("Are you sure you want to uninstall fathom? [y/N]: ")
		reader := bufio.NewReader(os.Stdin)
		response, _ := reader.ReadString('\n')
		response = strings.TrimSpace(strings.ToLower(response))

		if response != "y" && response != "yes" {
			fmt.Println("Uninstall cancelled.")
			return nil
		}
	}

	// Remove config directory
	if err := os.RemoveAll(configDir); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %v\n", configDir, err)
	} else {
		fmt.Printf("Removed: %s\n", configDir)
	}

	// Remove data directory
	if !uninstallKeepData {
		if err := os.RemoveAll(dataDir); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: failed to remove %s: %v\n", dataDir, err)
		} else {
			fmt.Printf("Removed: %s\n", dataDir)
		}
	}

	fmt.Println("\nFathom has been uninstalled.")
	fmt.Println("\nTo complete removal:")
	fmt.Println("  1. Remove the fathom binary from your PATH")
	fmt.Println("  2. If using systemd: systemctl --user disable --now fathom-agent")

	return nil
}
