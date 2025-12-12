# Hero Explainer Video Script (90 seconds)

**Purpose:** Homepage introduction to Fathom
**Length:** 90 seconds
**Style:** Clean motion graphics + terminal footage

---

## SCRIPT

### [0:00-0:15] THE PROBLEM

**VISUAL:** File icons scattered across screen, gradually multiplying. Folders labeled "cryo-em-2023", "lysozyme-project", "old-data-backup"

**VOICEOVER:**
> Your lab has terabytes of scientific data. Crystallography datasets. Cryo-EM micrographs. Sequence files. Scattered across servers, workstations, and shared drives.

---

### [0:15-0:25] THE PAIN

**VISUAL:** Calendar flipping, deadline approaching. Then a document labeled "Funder Data Report - DUE"

**VOICEOVER:**
> When funders ask for a data inventory, or you need to find that structure from two years ago, you're stuck with hours of manual searching.

---

### [0:25-0:40] THE FEAR

**VISUAL:** Red warning icon. Then various logos of cloud services with upload arrows.

**VOICEOVER:**
> The obvious solution—a tool that scans your files—raises obvious questions. What does it see? Where does that information go? Who else can access it?

---

### [0:40-0:55] THE SOLUTION

**VISUAL:** Fathom logo appears. Architecture diagram animates in: files → scanner → local database → report. A dotted line around "YOUR MACHINE" encompasses everything except optional server.

**VOICEOVER:**
> Fathom takes a different approach. It runs entirely on your machine. Scans your directories. Identifies file types. Groups them into datasets. Everything stays local.

---

### [0:55-1:10] THE PROOF

**VISUAL:** Terminal recording showing actual commands

**VOICEOVER:**
> It generates a summary report—just file counts, sizes, and types. No contents. No filenames. No paths unless you choose.

**TERMINAL SHOWS:**
```
$ fathom scan
Scanning /data/crystallography...
Found 342 scientific files (4.2 GB)

$ fathom report show
{
  "datasets": [{
    "file_counts": {"mtz": 42, "pdb": 38},
    "techniques": ["xray_crystallography"],
    ...
  }]
}
```

**VOICEOVER (continued):**
> You review every report before it goes anywhere. And the code is open source—read it yourself.

---

### [1:10-1:25] CTA

**VISUAL:** Download button. GitHub logo. Simple tagline.

**VOICEOVER:**
> Know what data you have. Keep it private. Try Fathom at fathom.science.

**TEXT ON SCREEN:**
```
fathom.science

Open source. Privacy first.
```

---

## PRODUCTION NOTES

### Visuals
- Clean, minimal motion graphics
- Dark terminal with readable font (16pt+)
- No stock footage
- Architecture diagram should be technically accurate

### Audio
- Conversational voiceover, not corporate
- No background music, or very subtle ambient
- Clear pronunciation of technical terms

### Pacing
- Don't rush the terminal demonstration
- Let the architecture diagram breathe
- The "fear" section should feel relatable, not melodramatic

### Branding
- Small Fathom logo in corner, not prominent until end
- Consistent with website color scheme
- No tagline until final frame

---

## ALTERNATE SHORT VERSIONS

### 30-second cut (for social)
Use sections: Problem (5s) → Solution (10s) → Terminal proof (10s) → CTA (5s)

### 15-second cut (for ads)
> "Catalog your scientific data without exposing it. Fathom runs locally, generates private reports. Open source at fathom.science."

---

## RECORDING CHECKLIST

- [ ] Terminal font size: 18pt minimum
- [ ] Clear scrollback before recording
- [ ] Use demo data directory (not real paths)
- [ ] Test audio levels
- [ ] Remove personal info from prompt
- [ ] Verify JSON output is readable at 1080p
