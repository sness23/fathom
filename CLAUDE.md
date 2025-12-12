# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Fathom is a security-first Unix agent and CLI tool for discovering, indexing, and cataloging scientific research data. It runs locally on researchers' workstations and lab servers to:

- Discover and index scientific data (crystallography, cryo-EM, NMR, omics)
- Classify datasets using rule-based heuristics
- Generate privacy-preserving summary reports
- Send only high-level metadata (never raw data) to a remote service

## Build Commands

```bash
# Build all binaries
make build

# Install to $GOPATH/bin
make install

# Run tests
make test

# Build individual components
make fathom       # CLI only
make agent        # Daemon only
make server       # Test server only
```

Requires Go 1.21+. Binaries are output to `bin/`.

## Project Structure

```
cmd/
├── fathom/           # CLI entrypoint
├── fathom-agent/     # Daemon entrypoint
└── fathom-server/    # Mock test server

internal/
├── cli/              # CLI commands (init, scan, status, config, report)
├── config/           # Configuration loading/saving
├── db/               # SQLite database operations
├── scanner/          # File discovery and metadata extraction
├── classifier/       # Rule-based file classification
├── report/           # Report generation
├── crypto/           # Ed25519 signing
├── client/           # Server communication
└── agent/            # Daemon logic with cron scheduling
```

## CLI Commands

```bash
fathom init                 # Setup agent, generate ID, choose paths
fathom scan                 # Scan and index files
fathom status               # Show index stats and last scan
fathom config show          # Display configuration
fathom config edit          # Open config in $EDITOR
fathom report generate      # Build report from index
fathom report show          # Display latest report
fathom report send          # Send report to server
fathom disable              # Disable scheduled scans
fathom uninstall            # Remove config and data
```

## Configuration

Location: `~/.config/fathom/config.yml`

```yaml
agent_id: "fthm-..."
server_url: "http://localhost:8080"
include_paths:
  - "/data/crystallography"
exclude_patterns:
  - "**/.git"
  - "**/node_modules"
max_index_size_gb: 50
send_paths: false
send_path_hashes: true
schedule:
  enabled: false
  cron: "0 2 * * *"
```

## Data Storage

- Config: `~/.config/fathom/`
- Database: `~/.local/share/fathom/index.db`
- Reports: `~/.local/share/fathom/reports/`
- Keys: `~/.local/share/fathom/keys/`

## Supported File Types

| Type | Extensions | Detection |
|------|------------|-----------|
| MTZ | .mtz | Magic bytes + extension |
| CIF | .cif, .mmcif | Content patterns |
| PDB | .pdb, .ent | Content patterns |
| MRC | .mrc, .mrcs, .map | Magic bytes |
| STAR | .star | Content patterns |
| FASTA | .fasta, .fa, .fna | Content patterns |
| FASTQ | .fastq, .fq | Extension |
| HDF5 | .h5, .hdf5 | Magic bytes |
| Notebook | .ipynb | Extension |

## Testing with Mock Server

```bash
# Terminal 1: Start test server
./bin/fathom-server --verbose

# Terminal 2: Initialize and scan
./bin/fathom init --path /path/to/data
./bin/fathom scan
./bin/fathom report generate
./bin/fathom report send
```

## Daemon Setup

```bash
# Run as systemd user service
cp fathom-agent.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable fathom-agent
systemctl --user start fathom-agent

# Or run directly
./bin/fathom-agent          # Run daemon
./bin/fathom-agent --once   # Single scan and exit
```

## Security Model

- All scanning runs on-device (no remote execution)
- Reports contain only aggregated metadata (file counts, types, sizes)
- Path hashing protects directory structure
- Ed25519 signatures authenticate reports
- Users can inspect reports before sending
