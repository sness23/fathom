# Fathom

**A privacy-first tool for discovering and cataloging scientific research data.**

Fathom helps researchers and lab administrators understand what scientific data exists on their systems—without ever exposing the data itself. It runs entirely on your machine, indexes your files locally, and only shares high-level summaries that you can inspect before sending.

## Why Fathom?

Scientific data is scattered across workstations, lab servers, and shared drives. Finding what you have—crystallography datasets, cryo-EM micrographs, sequence data—often means manual spelunking through nested directories.

Fathom automates this discovery while keeping your data private:

- **Runs locally**: All scanning happens on your machine. No remote code execution, ever.
- **You control what's shared**: Reports contain only aggregate metadata (file counts, types, sizes). You review every report before sending.
- **Cryptographically signed**: Ed25519 signatures authenticate your reports.
- **Path privacy**: Directory structures are hashed by default—even metadata stays private.

## Security Model

```
┌─────────────────────────────────────────────────────────────────┐
│                        YOUR MACHINE                              │
│                                                                  │
│   /data/crystallography/     ┌──────────────┐                   │
│   /data/cryo-em/        ───► │   Fathom     │ ───► Local Index  │
│   /data/sequences/           │   Scanner    │      (SQLite)     │
│                              └──────────────┘                   │
│                                     │                           │
│                                     ▼                           │
│                              ┌──────────────┐                   │
│                              │    Report    │ ◄── You inspect   │
│                              │  (metadata   │     before send   │
│                              │    only)     │                   │
│                              └──────────────┘                   │
│                                     │                           │
│                                     ▼                           │
│                              ┌──────────────┐                   │
│                              │   Ed25519    │                   │
│                              │  Signature   │                   │
│                              └──────────────┘                   │
└─────────────────────────────────┬───────────────────────────────┘
                                  │ HTTPS (only if you approve)
                                  ▼
                           ┌──────────────┐
                           │    Server    │
                           │ (aggregated  │
                           │  stats only) │
                           └──────────────┘
```

### What Fathom Sends (and What It Doesn't)

| Sent | NOT Sent |
|------|----------|
| File type counts (e.g., "42 MTZ files") | Actual file contents |
| Aggregate sizes (e.g., "1.2 TB total") | File names or paths (by default) |
| Technique classification (e.g., "cryo-EM") | Directory structures |
| Hashed hostname | Actual hostname |
| Date ranges | Specific timestamps |

**Your raw data never leaves your machine.**

## Installation

### From Source

Requires Go 1.21+

```bash
git clone https://github.com/sness23/fathom.git
cd fathom
make build
```

Binaries are output to `bin/`.

### Quick Install

```bash
# Install to $GOPATH/bin
make install
```

## Quick Start

```bash
# 1. Initialize Fathom and specify paths to scan
fathom init --path /data/crystallography --path /data/cryo-em

# 2. Scan your data
fathom scan

# 3. Check what was found
fathom status

# 4. Generate a report (local only)
fathom report generate

# 5. Review the report before sending
fathom report show

# 6. Send if you approve (optional)
fathom report send
```

## Supported Scientific Data Formats

Fathom recognizes and classifies files from multiple structural biology and omics disciplines:

| Technique | File Types | Detection |
|-----------|------------|-----------|
| **X-ray Crystallography** | `.mtz`, `.cif`, `.mmcif`, `.pdb`, `.ent` | Magic bytes + content patterns |
| **Cryo-EM** | `.mrc`, `.mrcs`, `.map`, `.star` | Magic bytes + content patterns |
| **Sequence/Omics** | `.fasta`, `.fa`, `.fna`, `.fastq`, `.fq` | Content patterns |
| **General Scientific** | `.h5`, `.hdf5`, `.ipynb` | Magic bytes + extension |

### Smart Classification

Fathom doesn't just count files—it understands what they mean:

- Groups files into **datasets** based on directory structure
- Identifies **experimental techniques** (X-ray, cryo-EM, NMR, omics)
- Detects **fragment screens**, **ligand complexes**, and **high-resolution structures**
- Flags datasets with **computational analysis** (Jupyter notebooks present)

## Commands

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
fathom uninstall            # Remove all config and data
```

## Configuration

Configuration lives at `~/.config/fathom/config.yml`:

```yaml
agent_id: "fthm-abc123..."
server_url: "https://your-server.example.com"

include_paths:
  - "/data/crystallography"
  - "/data/cryo-em"
  - "/home/user/projects"

exclude_patterns:
  - "**/.git"
  - "**/node_modules"
  - "**/tmp"
  - "**/*.log"

# Privacy controls
send_paths: false          # Never send actual paths
send_path_hashes: true     # Send hashed paths (default)

# Optional: automated scanning
schedule:
  enabled: false
  cron: "0 2 * * *"        # 2 AM daily

max_index_size_gb: 50
```

## Running as a Daemon

For automated scanning, run Fathom as a systemd user service:

```bash
# Copy the service file
mkdir -p ~/.config/systemd/user
cp fathom-agent.service ~/.config/systemd/user/

# Enable and start
systemctl --user daemon-reload
systemctl --user enable fathom-agent
systemctl --user start fathom-agent

# Check status
systemctl --user status fathom-agent
```

Or run directly:

```bash
./bin/fathom-agent          # Run daemon with scheduled scans
./bin/fathom-agent --once   # Single scan and exit
```

## Data Storage

All data stays on your machine:

| Data | Location | Permissions |
|------|----------|-------------|
| Configuration | `~/.config/fathom/` | User only |
| Database | `~/.local/share/fathom/index.db` | 0600 |
| Reports | `~/.local/share/fathom/reports/` | 0600 |
| Signing Keys | `~/.local/share/fathom/keys/` | 0600 |

## Example Report

Here's what a report looks like—aggregate metadata only:

```json
{
  "agent_id": "fthm-abc123",
  "hostname_hash": "7f83b1657ff1fc...",
  "generated_at": "2024-01-15T14:30:00Z",
  "scan_summary": {
    "directories_scanned": 847,
    "files_total": 12453,
    "files_indexed": 3291,
    "total_bytes_indexed": 1284729384729
  },
  "datasets": [
    {
      "dataset_id": "proj-lysozyme-screen",
      "path_hash": "a3f2c891...",
      "file_counts": {
        "mtz": 96,
        "pdb": 96,
        "cif": 12
      },
      "techniques": ["xray_crystallography"],
      "tags": ["structure_factors", "protein_structure", "possible_fragment_screen"],
      "total_bytes": 4823947234
    }
  ],
  "policy": {
    "send_paths": false,
    "send_path_hashes": true,
    "max_detail_level": "high_level_only"
  }
}
```

## Privacy FAQ

**Q: Can anyone see my actual files?**
A: No. Fathom never reads file contents (except magic bytes for type detection). Only aggregate counts and sizes are reported.

**Q: Are my directory paths exposed?**
A: By default, no. Paths are SHA-256 hashed. You can disable even this with `send_path_hashes: false`.

**Q: Can I see exactly what will be sent?**
A: Yes. Run `fathom report show` to inspect the full report before sending. Nothing is sent without your explicit `fathom report send` command.

**Q: Where is my data stored?**
A: All data (database, reports, keys) stays in `~/.local/share/fathom/` on your machine.

**Q: How are reports authenticated?**
A: Each agent generates an Ed25519 keypair. Reports are cryptographically signed to prevent tampering.

**Q: Can I completely remove Fathom and all its data?**
A: Yes. Run `fathom uninstall` to remove all configuration, database, reports, and keys.

## Building from Source

```bash
# Clone the repository
git clone https://github.com/sness23/fathom.git
cd fathom

# Build all components
make build

# Run tests
make test

# Install to $GOPATH/bin
make install
```

### Build Individual Components

```bash
make fathom       # CLI only
make agent        # Daemon only
make server       # Test server (for development)
```

## Development

```bash
# Start the mock test server
./bin/fathom-server --verbose

# In another terminal, test the full workflow
./bin/fathom init --path ./testdata
./bin/fathom scan
./bin/fathom report generate
./bin/fathom report show
./bin/fathom report send
```

## License

MIT License - see LICENSE file for details.

---

**Fathom**: Know what data you have, keep it private.
