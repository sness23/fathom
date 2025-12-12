package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/sness23/fathom/internal/agent"
)

var (
	runOnce = flag.Bool("once", false, "run a single scan and exit")
	version = flag.Bool("version", false, "print version and exit")
)

// Version information (set at build time)
var (
	Version   = "0.1.0"
	GitCommit = "unknown"
	BuildDate = "unknown"
)

func main() {
	flag.Parse()

	if *version {
		fmt.Printf("fathom-agent version %s\n", Version)
		fmt.Printf("  git commit: %s\n", GitCommit)
		fmt.Printf("  build date: %s\n", BuildDate)
		os.Exit(0)
	}

	a, err := agent.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		fmt.Fprintf(os.Stderr, "Run 'fathom init' to initialize the agent first.\n")
		os.Exit(1)
	}

	if *runOnce {
		if err := a.RunOnce(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		os.Exit(0)
	}

	if err := a.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
