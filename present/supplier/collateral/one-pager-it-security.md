# Fathom — Security Overview for IT Teams

*Technical summary for IT security review*

---

## FATHOM
### Local-first scientific data cataloging

---

### What It Does

Fathom is a command-line tool that indexes scientific research data (crystallography, cryo-EM, sequence files) on local filesystems and generates aggregate metadata reports. It is designed for researchers who need to catalog data without exposing contents.

---

### Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                       USER MACHINE                          │
│                                                             │
│  ┌───────────┐    ┌───────────┐    ┌───────────────────┐   │
│  │  Scanner  │───►│  SQLite   │───►│  Report Generator │   │
│  │           │    │  Database │    │                   │   │
│  └───────────┘    └───────────┘    └───────────────────┘   │
│       │                                      │              │
│       │ Reads:                               │ Outputs:     │
│       │ - Extension                          │ - File counts│
│       │ - Size                               │ - Sizes      │
│       │ - Mtime                              │ - Types      │
│       │ - Magic bytes (8)                    │ - Hashes     │
│       │                                      │              │
└───────────────────────────────────────────────┼──────────────┘
                                                │
                         HTTPS POST (explicit command only)
                                                │
                                                ▼
                                   ┌───────────────────┐
                                   │  Optional Server  │
                                   │  (self-hostable)  │
                                   └───────────────────┘
```

---

### Security Properties

| Property | Implementation |
|----------|----------------|
| **Code availability** | Fully open source (Go) |
| **Process privileges** | Runs as invoking user, no root required |
| **File access** | Read-only; reads extension, size, mtime, first 8 bytes |
| **Network activity** | None except explicit `report send` command |
| **Data storage** | Local SQLite in `~/.local/share/fathom/` |
| **Permissions** | Database and keys: 0600; config: 0644 |
| **Telemetry** | None |
| **Dependencies** | Go standard library only |

---

### Network Behavior

| Command | Network Activity |
|---------|------------------|
| `fathom init` | None |
| `fathom scan` | None |
| `fathom status` | None |
| `fathom report generate` | None |
| `fathom report show` | None |
| `fathom config *` | None |
| `fathom report send` | HTTPS POST to configured endpoint |

**Verification:** Run `tcpdump -i any` during any command except `report send`.

---

### Data Flow

**Input (per file):**
- File path (stored locally, hashed in reports)
- File extension
- File size (bytes)
- Modification time
- First 8 bytes (magic number detection, not stored)

**Output (in reports):**
- Aggregate file counts by type
- Aggregate sizes
- Technique classification (crystallography, cryo-EM, etc.)
- SHA-256 hashed paths (configurable)
- SHA-256 hashed hostname

**Never included:**
- File contents
- File names
- Unhashed paths (by default)
- User information

---

### Cryptography

| Use | Algorithm |
|-----|-----------|
| Report signing | Ed25519 |
| Path hashing | SHA-256 (truncated) |
| Hostname hashing | SHA-256 (truncated) |

Keys stored in `~/.local/share/fathom/keys/` with 0600 permissions.

---

### File Locations

| Data | Path | Permissions |
|------|------|-------------|
| Configuration | `~/.config/fathom/config.yml` | 0644 |
| Database | `~/.local/share/fathom/index.db` | 0600 |
| Reports | `~/.local/share/fathom/reports/` | 0600 |
| Private key | `~/.local/share/fathom/keys/agent_private_key.pem` | 0600 |
| Public key | `~/.local/share/fathom/keys/agent_public_key.pem` | 0644 |

---

### Deployment Options

1. **Air-gapped** — Never connect; reports stay local
2. **Self-hosted server** — Point to internal infrastructure
3. **Hosted service** — Connect to fathom.science API

---

### Removal

```bash
fathom uninstall
# Removes: ~/.config/fathom/, ~/.local/share/fathom/
```

Manual verification:
```bash
ls ~/.config/fathom/      # Should not exist
ls ~/.local/share/fathom/ # Should not exist
which fathom              # Remove binary manually
```

---

### Source Code Audit Points

| Component | File | Purpose |
|-----------|------|---------|
| Scanner | `internal/scanner/scanner.go` | File discovery |
| Metadata | `internal/scanner/metadata.go` | Type detection |
| Report | `internal/report/report.go` | Report generation |
| Crypto | `internal/crypto/crypto.go` | Key management, signing |
| Client | `internal/client/client.go` | Server communication |

Repository: `github.com/sness23/fathom`

---

### Contact

- **Security questions:** security@fathom.science
- **General support:** support@fathom.science
- **Security questionnaires:** Available on request (SIG, CAIQ)

---

*Last updated: [DATE]*
