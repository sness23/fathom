# Trust-Building Messaging Guide

## The Trust Challenge

Scientific data is career-defining. Unpublished structures represent years of work. Competitive advantage in research is real. Any tool that touches this data must overcome deep, rational skepticism.

This guide provides messaging frameworks to build trust with data suppliers (researchers, labs, institutions).

## Core Messaging Principles

### 1. Lead with the Limitation, Not the Feature

Instead of emphasizing what Fathom *can* do, emphasize what it *cannot* do.

**Traditional approach (less effective):**
> "Fathom scans your scientific data and generates comprehensive reports."

**Trust-first approach (more effective):**
> "Fathom cannot see your file contents. It cannot upload your data. It cannot run without your explicit command."

### 2. Prove, Don't Claim

Every claim should be immediately verifiable.

| Claim | Proof |
|-------|-------|
| "Open source" | Link to GitHub |
| "No network calls during scan" | Show how to verify with `tcpdump` |
| "Reports contain only metadata" | Show actual report JSON |
| "Easy to uninstall" | Document exact cleanup steps |

### 3. Acknowledge the Fear

Don't pretend concerns are irrational. Name them directly.

**Dismissive (bad):**
> "Rest assured, your data is safe with us."

**Acknowledging (good):**
> "You should be skeptical of any tool that scans your filesystem. Here's exactly how Fathom works, so you can decide if it meets your security requirements."

### 4. Give Control, Conspicuously

Every feature that gives users control should be prominently highlighted.

- Inspect reports before sending
- Choose what paths to include/exclude
- Disable path sharing entirely
- Uninstall with one command
- Self-host the server component
- Air-gap option (never connect)

## Messaging by Audience

### For Researchers

**Their concerns:**
- Competitive risk (someone sees my unpublished work)
- Time waste (another tool to learn)
- Trust (who is behind this?)

**Key messages:**
1. "Your data never leaves your machine"
2. "See exactly what gets shared before sharing"
3. "Takes 5 minutes to try, 1 command to uninstall"
4. "Open source—read the code yourself"

**Tone:** Peer-to-peer, technical, no hype

**Avoid:**
- Corporate language
- Promises about the future
- Vague security claims

### For Lab Managers

**Their concerns:**
- Will this work across our heterogeneous infrastructure?
- Can I get IT to approve this?
- Will it require ongoing maintenance?

**Key messages:**
1. "Single binary, no dependencies"
2. "Works on Linux and macOS, including shared filesystems"
3. "We provide IT security documentation"
4. "Set it and forget it with scheduled scans"

**Tone:** Practical, operational, solution-focused

### For IT/Security Teams

**Their concerns:**
- What access does this need?
- What network calls does it make?
- What's the attack surface?
- Is the code auditable?

**Key messages:**
1. "Runs as a normal user process—no root required"
2. "Zero network calls during scanning; optional HTTPS only for report submission"
3. "Open source with documented architecture"
4. "Can run completely air-gapped"

**Tone:** Technical, specific, documentation-heavy

### For PIs/Group Leaders

**Their concerns:**
- Liability if something goes wrong
- Time cost for the lab
- Actual benefit to the group

**Key messages:**
1. "Helps meet funder data management requirements"
2. "Gives you visibility into what data your lab has"
3. "No commitment—try it on one machine first"
4. "Full uninstall removes all traces"

**Tone:** Strategic, benefits-focused, low-risk

## Specific Messaging Frameworks

### The "What We Can't Do" Framework

Structure every security statement around limitations:

```
Fathom CANNOT:
✗ Read the contents of your scientific data files
✗ Upload files to any server
✗ Run any scans without your explicit command
✗ Send reports without your approval
✗ Access paths you haven't configured

Fathom CAN:
✓ Count files by type (e.g., "42 MTZ files")
✓ Calculate aggregate sizes (e.g., "1.2 TB total")
✓ Identify experimental techniques from file types
✓ Generate reports you review before sharing
```

### The "Verify It Yourself" Framework

Every claim includes a verification method:

```
CLAIM: "No network calls during scanning"
VERIFY: Run `tcpdump -i any host any` during `fathom scan`

CLAIM: "Reports contain only aggregate metadata"
VERIFY: Run `fathom report show` and inspect the JSON

CLAIM: "Open source"
VERIFY: Read the code at github.com/org/fathom

CLAIM: "Complete uninstall"
VERIFY: Run `fathom uninstall` and check ~/.config/fathom and ~/.local/share/fathom
```

### The "Compare and Contrast" Framework

Position against alternatives (fairly):

```
| Approach | Data Exposure | Automation | Maintenance |
|----------|---------------|------------|-------------|
| Manual cataloging | None | None | High |
| Cloud sync | Full upload | Automatic | Low |
| Custom scripts | Varies | One-time | High |
| Fathom | Metadata only | Scheduled | Low |
```

### The "Gradual Trust" Framework

Show a path from zero trust to full participation:

```
LEVEL 1: ZERO TRUST
→ Read the source code
→ Build from source
→ Run air-gapped (never connect)
→ Reports stay on your machine forever

LEVEL 2: LOCAL ONLY
→ Install the binary
→ Run scans locally
→ Generate and inspect reports
→ Delete reports after review

LEVEL 3: CONTROLLED SHARING
→ Send reports to your own server
→ You control the infrastructure
→ Data stays in your institution

LEVEL 4: FULL PARTICIPATION
→ Send reports to central service
→ Aggregate analysis across institutions
→ Your data contributes to community metrics
```

## Vocabulary Guide

### Words to Use

| Use | Because |
|-----|---------|
| "on your machine" | Emphasizes locality |
| "you review" | Emphasizes control |
| "aggregate" | Signals no individual file data |
| "metadata" | Technical accuracy |
| "open source" | Verifiability |
| "optional" | Choice and control |

### Words to Avoid

| Avoid | Why | Use Instead |
|-------|-----|-------------|
| "secure" | Vague, marketing-speak | "runs locally" + specifics |
| "trust us" | Asks for trust without earning it | "verify it yourself" |
| "safe" | Subjective | specific technical claims |
| "never" (for future) | Can't guarantee future | "currently" / "as of v1.0" |
| "we promise" | Unverifiable | Show, don't tell |
| "simple" | Subjective | Show the actual steps |
| "enterprise-grade" | Corporate buzzword | Specific security features |

### Phrases That Build Trust

- "Here's exactly what happens when you run..."
- "You can verify this by..."
- "The code for this is at..."
- "Before any data is sent, you'll see..."
- "If you're not comfortable, you can..."
- "Run `fathom uninstall` and everything is removed"

### Phrases That Destroy Trust

- "Rest assured..."
- "We take security seriously" (everyone says this)
- "State-of-the-art encryption" (vague)
- "Your data is safe with us" (unverifiable)
- "Best-in-class security" (meaningless)
- "We would never..." (promise about behavior)

## Objection Handling

### "How do I know it's not spying on me?"

**Response:**
"That's exactly the right question to ask about any tool that scans your files. Here's how to verify:

1. The code is open source—read what the scanner actually does
2. Run `tcpdump` during a scan to see network activity (there isn't any)
3. Check what files are created in ~/.local/share/fathom
4. Use `fathom report show` to see exactly what a report contains before sending

If any of that makes you uncomfortable, don't use it. We'd rather you trust no tool than trust one you shouldn't."

### "What if you get acquired or change your policies?"

**Response:**
"The tool runs entirely on your machine. Even if the organization behind Fathom disappeared tomorrow:

- Your local installation keeps working
- Your reports are stored locally
- You never have to send reports anywhere
- The code is open source—fork it if needed

There's no lock-in because there's no cloud dependency."

### "Our IT won't approve this"

**Response:**
"We provide documentation specifically for IT security reviews:

- Architecture document showing data flows
- Network behavior specification (spoiler: there's no network activity during scans)
- Threat model and what we do/don't protect against
- Answers to common security questionnaire questions

We're also happy to do a call with your IT team to answer specific questions."

### "I don't have time to evaluate another tool"

**Response:**
"Totally fair. Here's the minimum viable evaluation:

1. `fathom init --path /some/small/test/directory` (30 seconds)
2. `fathom scan` (depends on directory size)
3. `fathom report show` (see exactly what it found)
4. `fathom uninstall` (removes everything)

If you're not impressed after that, you've lost 10 minutes. If you are, you've found a tool that saves hours of manual cataloging."

## Sample Copy

### Homepage Hero

```
Know what scientific data you have.
Keep it private.

Fathom indexes your crystallography, cryo-EM, and sequence data—
without uploading anything. Review every report before sharing.

[Download] [See How It Works]
```

### Security Page Intro

```
You Should Be Skeptical

Any tool that scans your scientific data should be examined carefully.
Here's exactly how Fathom works, what it can and cannot access, and
how to verify our claims yourself.

We'd rather you use no tool than trust one you shouldn't.
```

### FAQ Intro

```
Common Questions

We've tried to anticipate the questions a careful researcher would ask
before running any software on their data. If we've missed something,
open an issue on GitHub—we'll add it here.
```

### Email Subject Lines (for outreach)

**Effective:**
- "Quick question about your cryo-EM data organization"
- "Tool for cataloging crystallography data (open source, local-only)"
- "Data inventory for [LAB NAME] - no upload required"

**Ineffective:**
- "Revolutionary data management solution!"
- "You won't believe how easy data cataloging can be"
- "Exclusive invitation to try Fathom"

## Checklist: Before Publishing Any Content

- [ ] Does it lead with limitations/controls, not features?
- [ ] Is every claim verifiable?
- [ ] Does it acknowledge legitimate concerns?
- [ ] Does it avoid vague security language?
- [ ] Would a skeptical researcher find it credible?
- [ ] Is there a clear way to verify claims yourself?
- [ ] Does it respect the reader's intelligence?
- [ ] Is the tone peer-to-peer, not sales-y?
