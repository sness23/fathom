# Full Demo Video Script (5 minutes)

**Purpose:** Complete workflow demonstration for evaluators
**Length:** 5 minutes
**Style:** Screen recording with voiceover
**Audience:** Researchers, lab managers, IT reviewing the tool

---

## SCRIPT

### [0:00-0:20] INTRODUCTION

**VISUAL:** Title card, then terminal window

**VOICEOVER:**
> This video walks through the complete Fathom workflow—from installation to reviewing your first report. Everything you'll see runs locally on this machine. No network calls until we explicitly send a report at the end.

---

### [0:20-1:00] INSTALLATION

**VISUAL:** Terminal showing commands

**VOICEOVER:**
> Let's start by installing Fathom. You can download a pre-built binary or build from source. I'll build from source so you can see there's nothing hidden.

**TERMINAL:**
```bash
$ git clone https://github.com/sness23/fathom
Cloning into 'fathom'...

$ cd fathom

$ make build
go build -o bin/fathom ./cmd/fathom
go build -o bin/fathom-agent ./cmd/fathom-agent

$ ls bin/
fathom  fathom-agent  fathom-server

$ ./bin/fathom --version
fathom version 0.1.0
```

**VOICEOVER:**
> That's it. Single binary, no dependencies beyond Go for building. Let's move it somewhere convenient.

**TERMINAL:**
```bash
$ sudo cp bin/fathom /usr/local/bin/
$ fathom --help
```

---

### [1:00-1:50] INITIALIZATION

**VISUAL:** Terminal showing init process

**VOICEOVER:**
> Now let's initialize Fathom. This creates a configuration file and generates cryptographic keys for signing reports.

**TERMINAL:**
```bash
$ fathom init --path /data/demo-lab
Initializing Fathom...
Generated agent ID: fthm-a1b2c3d4
Generated Ed25519 keypair
Created config at ~/.config/fathom/config.yml

Configured to scan:
  - /data/demo-lab

Run 'fathom scan' to index your files.
```

**VOICEOVER:**
> Let's look at that config file.

**TERMINAL:**
```bash
$ fathom config show
agent_id: fthm-a1b2c3d4
server_url: https://api.fathom.science
include_paths:
  - /data/demo-lab
exclude_patterns:
  - "**/.git"
  - "**/node_modules"
send_paths: false
send_path_hashes: true
```

**VOICEOVER:**
> Notice the privacy settings at the bottom. By default, actual paths are never sent—only SHA-256 hashes. You can disable even that if you want maximum privacy.

---

### [1:50-2:50] SCANNING

**VISUAL:** Terminal showing scan with progress

**VOICEOVER:**
> Let's scan. This demo directory has typical structural biology data—crystallography and cryo-EM files.

**TERMINAL:**
```bash
$ fathom scan
Scanning /data/demo-lab...
  [████████████████████████████████] 100%

Scan complete:
  Directories: 47
  Files found: 1,284
  Scientific files indexed: 342
  Total size: 4.2 GB

File types found:
  mtz:    42 files (890 MB)
  pdb:    38 files (12 MB)
  cif:    15 files (45 MB)
  mrc:    156 files (2.8 GB)
  star:   23 files (180 MB)
  fasta:  68 files (95 MB)

Run 'fathom status' for index details.
Run 'fathom report generate' to create a report.
```

**VOICEOVER:**
> Fathom identified 342 scientific files across multiple types. It detected both crystallography data—MTZ, PDB, CIF files—and cryo-EM data—MRC micrographs and STAR files. Plus some sequence data.

> Important: during this entire scan, zero network requests were made. Everything is stored locally in a SQLite database.

---

### [2:50-3:00] STATUS CHECK

**VISUAL:** Terminal showing status

**TERMINAL:**
```bash
$ fathom status
Index Status:
  Files indexed: 342
  Total size: 4.2 GB
  Datasets identified: 4
  Last scan: 2024-01-15 14:32:00

Database: ~/.local/share/fathom/index.db (2.1 MB)
```

---

### [3:00-4:10] REPORT GENERATION & REVIEW

**VISUAL:** Terminal showing report generation and output

**VOICEOVER:**
> Now let's generate a report. This is what would be sent to a server—but only if you approve.

**TERMINAL:**
```bash
$ fathom report generate
Classifying datasets...
Generating report...
Report saved to ~/.local/share/fathom/reports/report-2024-01-15-143500.json
```

**VOICEOVER:**
> Before sending anything, let's see exactly what's in this report.

**TERMINAL:**
```bash
$ fathom report show
```

**VISUAL:** Report JSON scrolls by, pause on key sections

**VOICEOVER:**
> Here's the full report. Let me highlight what's included—and what's not.

> The agent ID is a random identifier. The hostname is SHA-256 hashed—you can't reverse it to get our actual hostname.

> The scan summary shows aggregate numbers: 47 directories, 342 files, 4.2 gigabytes. No individual file information.

> Each dataset shows file counts by type, detected techniques, and tags like "structure factors" or "possible fragment screen." Notice the path_hash field—that's the hashed directory path, not the real one.

> At the bottom, the policy section confirms our privacy settings: send_paths is false, send_path_hashes is true.

**VOICEOVER:**
> Critically, nowhere in this report will you find: actual file names, directory paths, file contents, or any identifying information about specific structures.

---

### [4:10-4:35] OPTIONAL: SENDING

**VISUAL:** Terminal showing send command

**VOICEOVER:**
> If you're satisfied with the report, you can send it. This is the only command that makes a network request.

**TERMINAL:**
```bash
$ fathom report send
Sending report to https://api.fathom.science...
Report sent successfully.
Report ID: rpt-x7y8z9
```

**VOICEOVER:**
> But you don't have to send anything. Many users just use Fathom locally to understand what data they have—the reports never leave their machine.

---

### [4:35-5:00] CLEANUP & CLOSING

**VISUAL:** Terminal showing uninstall

**VOICEOVER:**
> Finally, if you decide Fathom isn't for you, one command removes everything.

**TERMINAL:**
```bash
$ fathom uninstall
This will remove:
  - Config: ~/.config/fathom/
  - Database: ~/.local/share/fathom/index.db
  - Reports: ~/.local/share/fathom/reports/
  - Keys: ~/.local/share/fathom/keys/

Proceed? [y/N] y
Removed all Fathom data.
```

**VOICEOVER:**
> No traces left behind.

> That's Fathom. A local-first tool to catalog your scientific data without exposing it. The code is open source on GitHub. Try it, read the source, verify it does what we say.

> Thanks for watching.

**VISUAL:** End card with links
```
fathom.science
github.com/sness23/fathom

Open source. Privacy first.
```

---

## PRODUCTION NOTES

### Setup
- Clean terminal, dark theme
- Font size: 18pt
- Demo data directory with realistic file structure
- Remove any personal info from shell prompt

### Recording
- Record at 1920x1080 or 4K
- Use actual commands (not fake output)
- Allow natural pauses when output appears
- Don't speed up—let viewers follow

### Editing
- Add chapter markers at each section
- Include timestamps in description
- Don't over-edit; authenticity matters
- Add captions

### Demo Data Structure
```
/data/demo-lab/
├── crystallography/
│   ├── lysozyme-screen/
│   │   ├── *.mtz (42 files)
│   │   └── *.pdb (38 files)
│   └── refinement/
│       └── *.cif (15 files)
├── cryo-em/
│   ├── micrographs/
│   │   └── *.mrc (156 files)
│   └── processing/
│       └── *.star (23 files)
└── sequences/
    └── *.fasta (68 files)
```

---

## CHAPTER MARKERS (for YouTube)

```
0:00 Introduction
0:20 Installation
1:00 Initialization
1:50 Scanning your data
2:50 Status check
3:00 Generating a report
3:30 Reviewing report contents
4:10 Sending (optional)
4:35 Uninstalling
4:50 Closing
```
