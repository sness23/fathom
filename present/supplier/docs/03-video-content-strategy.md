# Video Content Strategy for Supplier Engagement

## Why Video?

Scientific audiences are time-constrained. A well-crafted video can:
- Communicate the core value proposition in under 2 minutes
- Demonstrate the actual workflow (seeing is believing)
- Build trust by showing real terminal output
- Reach audiences who won't read documentation first

## Video Types to Produce

### 1. Hero Explainer Video (60-90 seconds)

**Purpose:** First introduction to Fathom, embedded on homepage

**Format:** Animated explainer with some terminal footage

**Script Structure:**
```
[0:00-0:15] THE PROBLEM
"Scientific data is scattered across lab servers, workstations, and
shared drives. Finding what you have—and proving it to funders—means
hours of manual cataloging."

[0:15-0:35] THE FEAR
"But any tool that scans your files raises questions. What does it
see? Where does that data go? Can you trust it?"

[0:35-0:55] THE SOLUTION
"Fathom runs entirely on your machine. It indexes your scientific
data—crystallography, cryo-EM, sequences—and generates a summary
report. That report only contains aggregate information: file counts,
types, sizes. Never file contents. Never paths unless you choose."

[0:55-1:10] THE PROOF
[Show terminal: fathom scan, fathom report show]
"You review every report before it goes anywhere. And the code is
open source—audit it yourself."

[1:10-1:20] CTA
"Know what data you have. Keep it private. Try Fathom today."
```

**Production Notes:**
- Professional but not slick (avoid corporate video feel)
- Use actual terminal footage, not mockups
- Include architecture diagram animation
- Voiceover should sound like a scientist, not a marketer
- No background music (or very subtle)

### 2. Full Demo Video (3-5 minutes)

**Purpose:** Show complete workflow for serious evaluators

**Format:** Screen recording with voiceover

**Script Structure:**
```
[0:00-0:30] INTRODUCTION
"This video walks through the complete Fathom workflow, from
installation to reviewing your first report."

[0:30-1:00] INSTALLATION
- Show download from website
- Verify checksum
- Run make install
- Confirm binary works

[1:00-2:00] INITIALIZATION
- Run fathom init
- Explain path selection
- Show config file
- Point out privacy settings

[2:00-3:00] SCANNING
- Run fathom scan on sample data
- Show progress output
- Explain what's being detected
- Run fathom status

[3:00-4:00] REPORT GENERATION & REVIEW
- Run fathom report generate
- Run fathom report show
- Walk through each section of the report
- Highlight what IS and ISN'T included
- Show path hashing

[4:00-4:30] OPTIONAL: SENDING
- Explain this is optional
- Show fathom report send
- Show confirmation

[4:30-5:00] CLEANUP
- Show fathom uninstall
- Confirm everything is removed
- Closing CTA
```

**Production Notes:**
- Use real scientific data (anonymized/synthetic if needed)
- Pause on important output
- Use terminal zoom for readability
- Include chapter markers for YouTube

### 3. Security Deep-Dive (5-8 minutes)

**Purpose:** For IT teams and skeptical technical users

**Format:** Screen recording + diagram overlays

**Content:**
```
1. Architecture walkthrough
   - What binaries exist
   - What files are created
   - What network calls are made (none by default)

2. Code tour
   - Show scanner code (what it reads)
   - Show report generation (what it includes)
   - Show crypto implementation

3. Network verification
   - Run with network monitoring
   - Show zero outbound connections during scan

4. Report inspection
   - Generate report
   - Show exact JSON structure
   - Demonstrate path hashing

5. Uninstall verification
   - Run fathom uninstall
   - Show filesystem before/after
```

**Production Notes:**
- This video should be detailed and slow
- Target audience will pause and inspect
- Include timestamps for each section
- Consider publishing as blog post + video

### 4. Use Case Videos (2-3 minutes each)

**Purpose:** Show specific scenarios that resonate with different personas

**Videos to Create:**

**a) "Cataloging a Crystallography Lab"**
- Show scanning a directory with MTZ, PDB, CIF files
- Highlight fragment screen detection
- Show dataset grouping

**b) "Cryo-EM Facility Inventory"**
- Show scanning MRC, STAR files
- Highlight large file handling
- Show particle count detection

**c) "Preparing for Funder Compliance"**
- Show generating a report
- Explain what funders typically request
- Show how report meets requirements without exposing data

**d) "IT Security Review"**
- Walk through security documentation
- Show code audit approach
- Demonstrate network isolation

### 5. Quick Tips / Shorts (30-60 seconds)

**Purpose:** Social media, discoverability, quick answers

**Topics:**
- "How to verify Fathom isn't phoning home" (network monitoring demo)
- "Understanding path hashing in 60 seconds"
- "How to inspect your report before sending"
- "One command to completely uninstall"
- "Setting up scheduled scans"

## Production Guidelines

### Visual Style

**Do:**
- Clean terminal with readable font size
- Dark terminal theme (easier on eyes)
- Simple diagrams with clear labels
- Subtle transitions
- Real output, not mockups

**Don't:**
- Flashy animations
- Corporate b-roll
- Stock footage of "scientists"
- Heavy motion graphics
- Background music that competes with voiceover

### Audio

- Clear voiceover, conversational tone
- No background music for technical demos
- Subtle ambient music okay for explainer video
- Normalize audio levels
- Include captions/subtitles

### Branding

- Minimal branding (small logo, not intrusive)
- Consistent color scheme with website
- Same fonts as documentation
- No "subscribe and hit the bell" calls to action

### Technical Requirements

**Recording:**
- 1920x1080 minimum (4K if terminal text)
- 30fps for screen recordings
- High-quality microphone (no laptop mic)
- Quiet recording environment

**Terminal Setup:**
- Increase font size (16-20pt minimum)
- High contrast theme
- Remove personal info from prompt
- Clear scrollback before recording
- Use synthetic/demo data

**Editing:**
- Cut dead time but don't make it feel rushed
- Add chapter markers
- Include captions
- Compress thoughtfully (don't destroy terminal text)

## Distribution Strategy

### Primary Platforms

| Platform | Content | Notes |
|----------|---------|-------|
| Website | Hero video, demo | Self-hosted or YouTube embed |
| YouTube | All videos | Full descriptions, chapters |
| GitHub | Demo video link | In README |

### Secondary Platforms

| Platform | Content | Notes |
|----------|---------|-------|
| Twitter/X | Shorts, clips | Native upload for engagement |
| LinkedIn | Explainer, use cases | Professional audience |
| Conference talks | Custom versions | Adapt for specific audiences |

### SEO Considerations

- Descriptive titles: "Fathom Demo: Privacy-First Scientific Data Cataloging"
- Full transcripts in description
- Relevant tags: structural biology, data management, privacy, cryo-EM, crystallography
- Custom thumbnails (not auto-generated)

## Production Timeline

**Phase 1: Hero Video**
- Script: 1 week
- Production: 1 week
- Review/revision: 1 week
- Total: 3 weeks

**Phase 2: Demo Video**
- Script: 3 days
- Recording: 2 days
- Editing: 3 days
- Total: 1.5 weeks

**Phase 3: Security Deep-Dive**
- Preparation: 1 week
- Recording: 2 days
- Editing: 3 days
- Total: 2 weeks

**Phase 4: Use Case Videos**
- 2 weeks per video (can parallelize)

## Success Metrics

| Metric | Target |
|--------|--------|
| Hero video completion rate | >60% |
| Demo video to download conversion | >10% |
| Average watch time | >50% of length |
| YouTube click-through rate | >4% |
| Video-attributed downloads | Track with UTM |

## Budget Considerations

### DIY Approach (Recommended for Authenticity)
- Screen recording: OBS (free)
- Editing: DaVinci Resolve (free)
- Microphone: ~$100 USB mic
- Total: <$200

### Professional Production
- Explainer video: $3,000-10,000
- Demo videos: $500-2,000 each
- Consider for hero video only

### Hybrid Approach
- Professional hero video
- DIY technical demos (more authentic anyway)
- This resonates better with technical audiences

## Sample Script: 90-Second Explainer

```
[VISUAL: Scattered file icons across screen]
VOICEOVER: Your lab has terabytes of scientific data. Crystallography
datasets. Cryo-EM micrographs. Sequence files.

[VISUAL: Question marks appearing over files]
VOICEOVER: But where is it all? Which projects are active? What's
taking up space? And when funders ask for an inventory...

[VISUAL: Person looking overwhelmed]
VOICEOVER: ...you're stuck with manual cataloging.

[VISUAL: Red warning symbol]
VOICEOVER: The obvious solution—a tool that scans your files—raises
obvious concerns. What does it see? Where does that information go?

[VISUAL: Fathom logo appears]
VOICEOVER: Fathom takes a different approach.

[VISUAL: Architecture diagram animating]
VOICEOVER: It runs entirely on your machine. Scans your directories.
Identifies scientific file types. Groups them into datasets.

[VISUAL: Report JSON appearing]
VOICEOVER: Then it generates a summary—just file counts, sizes, and
types. No file contents. No paths unless you choose.

[VISUAL: Terminal showing "fathom report show"]
VOICEOVER: You review every report before it goes anywhere.

[VISUAL: GitHub logo]
VOICEOVER: And the code is open source. Audit it yourself.

[VISUAL: Download button]
VOICEOVER: Know what data you have. Keep it private.
Try Fathom at fathom.science.

[END]
```
