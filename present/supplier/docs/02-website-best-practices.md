# Website Best Practices for Supplier Engagement

## Research Summary

This document synthesizes best practices for building trust-focused websites targeting scientific/technical audiences who are inherently skeptical about data privacy.

## Key Principles

### 1. Security Posture Should Be Immediately Visible

Research shows that for privacy-sensitive tools, security information should not be buried in documentation—it should be the first thing visitors see.

**Best Practices:**
- Hero section should mention privacy/security within first 10 words
- Visual architecture diagram above the fold
- "What we collect" vs "What we don't" comparison visible without scrolling
- Security certifications/audits prominently displayed (if applicable)

**Examples to Study:**
- Signal.org - leads with "Privacy, simplified"
- ProtonMail - security architecture front and center
- 1Password - transparent security model documentation

### 2. Technical Audiences Require Technical Proof

Scientists and developers don't trust marketing claims. They trust code, documentation, and peer review.

**Best Practices:**
- Link to GitHub repository prominently
- Show actual code snippets demonstrating privacy features
- Provide cryptographic details (algorithm choices, key management)
- Document what network requests are made (or not made)
- Offer reproducible verification steps

**Content to Include:**
```
- Security whitepaper (PDF, detailed)
- Architecture documentation
- Threat model document
- Third-party audit results (if any)
- Bug bounty program details (if any)
```

### 3. Show, Don't Tell

Abstract claims ("we respect your privacy") are worthless. Concrete demonstrations build trust.

**Best Practices:**
- Interactive demo showing exactly what a report contains
- Live example of hashed vs. unhashed data
- Screenshot walkthrough of the `report show` command
- Video of complete workflow from install to inspection

**Example Section:**
```
"Here's exactly what gets sent:"
[Interactive JSON viewer with actual sample report]
[Toggle: "Show with path hashing" / "Show without"]
```

### 4. Address Objections Proactively

Don't wait for FAQ—address concerns in the main flow.

**Common Objections to Address:**
1. "How do I know it's not phoning home?"
   → Show network monitoring proof, open source code

2. "What if you get acquired / go out of business?"
   → Local-only operation, no lock-in, easy export

3. "Our IT will never approve this"
   → Link to IT security documentation, offer deployment review

4. "I don't have time to evaluate this"
   → 5-minute trial, one-command uninstall

### 5. Reduce Friction to Zero

Every click, form field, or account requirement loses potential users.

**Best Practices:**
- No account required for download
- No email capture before trying the tool
- Single command installation
- Immediate value (scan results) within 2 minutes
- Clear uninstall path mentioned on download page

**Anti-patterns to Avoid:**
- "Request demo" as only CTA
- Required registration
- "Contact sales" for technical documentation
- Gated security whitepapers

## Recommended Site Structure

```
/
├── Home (hero + value prop + security summary)
├── How It Works (architecture diagram + workflow)
├── Security (detailed security model)
│   ├── Architecture
│   ├── What We Collect
│   ├── Cryptography
│   └── Threat Model
├── For IT Teams (deployment, compliance, audit)
├── Documentation
│   ├── Quick Start
│   ├── Configuration
│   ├── CLI Reference
│   └── FAQ
├── Download (direct link, no gates)
├── Community (GitHub, discussions)
└── About (team, mission, contact)
```

## Page-by-Page Recommendations

### Home Page

**Above the Fold:**
- Headline: Clear value prop mentioning privacy
- Subhead: One-sentence explanation
- Architecture diagram (simplified)
- Two CTAs: "Download" (primary) + "Learn How It Works" (secondary)

**Below the Fold:**
- "What Fathom Sends vs. Doesn't Send" table
- Supported file types
- How it works (3 steps)
- Testimonials (when available)
- FAQ preview (top 3 questions)

**Example Hero:**
```
HEADLINE: Catalog your scientific data without exposing it.

SUBHEAD: Fathom scans your local files and generates privacy-preserving
summaries. Your data never leaves your machine.

[Download for Linux/Mac]  [See How It Works]

        ┌─────────────────────────────────┐
        │  Diagram showing local-only     │
        │  processing with "no upload"    │
        │  indicator                      │
        └─────────────────────────────────┘
```

### Security Page

This is the most important page for technical audiences.

**Sections:**
1. Security Model Overview (narrative)
2. Architecture Diagram (detailed)
3. Data Flow (what happens at each step)
4. Cryptographic Choices (Ed25519, SHA-256, why)
5. What Gets Collected (exhaustive list)
6. What Never Gets Collected (explicit guarantees)
7. Network Behavior (when/if any requests are made)
8. Local Storage (what's stored, permissions, encryption)
9. Threat Model (what we protect against, what we don't)
10. Verification Steps (how to audit yourself)

### For IT Teams Page

Dedicated page for institutional reviewers.

**Content:**
- Deployment architecture options
- Network requirements (can be air-gapped)
- File permissions and access patterns
- Compliance mapping (GDPR, HIPAA considerations)
- Security questionnaire answers (SIG, CAIQ format)
- Contact for security review calls

### Download Page

**Requirements:**
- Direct download links (no redirects through marketing pages)
- Checksums for verification
- GPG signatures (if possible)
- Clear system requirements
- Installation instructions for each platform
- "Verify your download" section
- "How to uninstall" section (builds trust)

## Design Recommendations

### Visual Language

- **Clean, minimal**: Scientific audiences distrust flashy marketing
- **Diagrams over illustrations**: Technical accuracy over aesthetic
- **Monospace for code/data**: Reinforces technical credibility
- **Muted colors**: Professional, not startup-y
- **No stock photos**: Especially no "diverse team in meeting room"

### Typography

- Clear hierarchy
- Readable at small sizes (code examples)
- Good monospace font for technical content
- Avoid marketing-style large text

### Trust Indicators

- Open source badges (GitHub stars, forks)
- Security audit badges (if applicable)
- Institution logos using the tool (with permission)
- "Last updated" dates on documentation
- Commit activity indicators

## Technical Implementation Notes

### Static Site Recommended

For a security-focused tool, a static site is ideal:
- No server-side vulnerabilities
- Easy to audit
- Fast loading
- Can be hosted on GitHub Pages

**Recommended Stack:**
- Hugo, Astro, or 11ty for static generation
- Minimal JavaScript (only for interactive demos)
- No third-party analytics (or self-hosted only)
- No tracking cookies
- CSP headers configured

### Performance

- Target <2s load time
- No heavy frameworks
- Optimize images
- Preload critical assets

### Accessibility

- WCAG 2.1 AA compliance
- Keyboard navigation
- Screen reader compatibility
- High contrast support

## Measurement

### Key Metrics

| Metric | Tool | Target |
|--------|------|--------|
| Time to first download click | Analytics | <60 seconds |
| Security page views | Analytics | >30% of visitors |
| Download completion | Direct tracking | >50% of clicks |
| Documentation engagement | Scroll depth | >50% scroll |
| Bounce rate | Analytics | <40% |

### User Research

- Interview 5 potential users before launch
- A/B test hero messaging
- Heat map analysis on security page
- Exit surveys for non-converters

## References

- [Signal.org](https://signal.org) - Privacy-first messaging
- [ProtonMail](https://protonmail.com) - Secure email
- [Tailscale](https://tailscale.com) - Security docs done well
- [Fly.io](https://fly.io) - Developer-focused clear communication
- [Linear](https://linear.app) - Clean, technical aesthetic
