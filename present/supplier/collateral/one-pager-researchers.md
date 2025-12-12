# Fathom — One-Pager for Researchers

*Designed for print or PDF. Clean, single page.*

---

## FATHOM
### Catalog your scientific data without exposing it.

---

**The Problem**

Your scientific data—crystallography datasets, cryo-EM micrographs, sequence files—is scattered across servers, workstations, and shared drives. When funders request a data inventory, or you need to locate that structure from years ago, you're stuck with manual searching.

**The Risk**

Most cataloging tools require uploading data or running cloud-connected services. For unpublished research, that's unacceptable.

---

### How Fathom Works

```
YOUR MACHINE
┌─────────────────────────────────────────┐
│                                         │
│   Your Files  →  Scanner  →  Local DB   │
│                                         │
│              ↓                          │
│         Report (JSON)                   │
│         You inspect ←────────────────   │
│                                         │
└─────────────────────────────────────────┘
         ↓ (only if you approve)
      Server (metadata only)
```

1. **Initialize** — Point Fathom at your data directories
2. **Scan** — Index files locally (no network activity)
3. **Review** — Inspect the report before sharing
4. **Send** — Optional; or keep reports entirely local

---

### What Fathom Sends vs. Doesn't Send

| ✓ Sent (if you approve) | ✗ Never sent |
|-------------------------|--------------|
| File type counts ("42 MTZ files") | File contents |
| Aggregate sizes ("1.2 TB") | File names |
| Technique classification | Directory paths (default) |
| Date ranges | Actual hostname |

---

### Supported File Types

| Technique | Extensions |
|-----------|------------|
| X-ray Crystallography | .mtz, .cif, .pdb, .ent |
| Cryo-EM | .mrc, .mrcs, .star, .map |
| Sequences / Omics | .fasta, .fastq, .fa, .fq |
| General Scientific | .h5, .hdf5, .ipynb |

---

### Quick Start

```bash
# 1. Install
make install

# 2. Initialize
fathom init --path /data/crystallography

# 3. Scan
fathom scan

# 4. Review
fathom report show

# 5. Uninstall (if needed)
fathom uninstall
```

---

### Security Highlights

- **Open source** — Read the code yourself
- **Local-first** — All scanning happens on your machine
- **No telemetry** — Zero analytics or crash reporting
- **You control sharing** — Review reports before sending
- **Clean uninstall** — One command removes everything

---

### Links

- **Website:** fathom.science
- **Source:** github.com/sness23/fathom
- **Security docs:** fathom.science/security
- **Contact:** hello@fathom.science

---

*Open source. Privacy first. Built for researchers.*
