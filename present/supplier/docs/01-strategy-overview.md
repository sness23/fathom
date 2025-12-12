# Supplier Engagement Strategy Overview

## Context

"Suppliers" in the Fathom context are research institutions, labs, and individual scientists who have scientific data (crystallography, cryo-EM, omics) that they might contribute to aggregated datasets or allow to be cataloged. These are busy researchers who are:

1. **Protective of their data** - years of work, unpublished results, competitive advantage
2. **Time-constrained** - they won't read long documents or sit through lengthy onboarding
3. **Technically sophisticated** - they understand what hashing means, what metadata is
4. **Risk-averse** - one data breach could end careers

## Core Challenge

The fundamental tension: we need suppliers to trust us with information about their data, while they have every reason to be skeptical of any tool that scans their filesystems.

## Strategic Pillars

### 1. Radical Transparency

Every piece of communication must reinforce: **"You control everything. We see nothing you don't explicitly share."**

- Open source code (they can audit)
- Reports are human-readable JSON (they can inspect)
- No automatic uploads (explicit command required)
- Local-first architecture (no phone-home telemetry)

### 2. Peer Validation

Scientists trust other scientists more than they trust companies or platforms.

- Testimonials from respected labs
- Published papers using the tool
- Conference presentations at domain-specific venues (ACA, 3DEM, ISMB)
- Endorsements from structural biology leaders

### 3. Low-Friction Entry

The easier it is to try (and uninstall), the more likely they'll try.

- Single binary, no dependencies
- Works on existing infrastructure (no cloud required)
- `fathom uninstall` removes everything
- No account creation required for local use

### 4. Institutional Alignment

Many scientists can't make data-sharing decisions alone—IT, legal, and PIs are involved.

- Provide materials for IT security review
- Offer institutional agreements
- Create "safe harbor" documentation for legal teams
- Support air-gapped deployments

## Target Personas

### Primary: The Lab Manager / Senior Postdoc

- **Role**: Manages lab data, coordinates with IT
- **Pain**: Doesn't know what data exists across lab members' directories
- **Motivation**: Organization, compliance, preventing data loss
- **Concern**: Will this expose our unpublished work?

### Secondary: The PI / Group Leader

- **Role**: Signs off on data sharing decisions
- **Pain**: Pressure to share data (funder mandates, journals) but no easy way
- **Motivation**: Compliance, collaboration opportunities, visibility
- **Concern**: Competitive risk, legal liability

### Tertiary: The Core Facility Director

- **Role**: Manages shared instrumentation and data
- **Pain**: Massive data volumes, no catalog, users leave without documentation
- **Motivation**: Better service to users, justify funding
- **Concern**: Privacy across multiple user groups

## Engagement Funnel

```
AWARENESS          CONSIDERATION         TRIAL              ADOPTION
    │                    │                 │                    │
    ▼                    ▼                 ▼                    ▼
 Website             Security           Install              Scheduled
 Videos              FAQ                First scan           scans
 Conf talks          Code audit         Status check         Reports
 Word of mouth       IT review          Report preview       Community
```

### Stage 1: Awareness
- How they discover Fathom exists
- Channels: conferences, Twitter/X, preprints, lab websites, word of mouth

### Stage 2: Consideration
- They're interested but need to validate safety
- Content: security documentation, code audits, testimonials, FAQ

### Stage 3: Trial
- They install and run their first scan
- Experience: 5-minute setup, immediate value, easy exit

### Stage 4: Adoption
- Regular use, scheduled scans, report sharing
- Support: documentation, community, feature requests

## Success Metrics

| Stage | Metric | Target |
|-------|--------|--------|
| Awareness | Website visitors | 1000/month |
| Awareness | Video views | 500/video |
| Consideration | GitHub stars | 500 |
| Consideration | Security doc downloads | 200/month |
| Trial | Downloads/installs | 100/month |
| Trial | First scan completion | 70% of installs |
| Adoption | Weekly active users | 50 |
| Adoption | Reports generated | 200/month |

## Key Messages

### Primary Message
> "Know what scientific data you have—without exposing any of it."

### Supporting Messages
1. "Runs entirely on your machine. Your data never leaves."
2. "Review every report before sharing. Nothing automatic."
3. "Open source. Audit the code yourself."
4. "One command to uninstall. We make leaving easy."

## Competitive Positioning

| Alternative | Fathom Advantage |
|-------------|------------------|
| Manual cataloging | Automated, consistent, up-to-date |
| Cloud sync (Dropbox, etc.) | No data upload, privacy preserved |
| Custom scripts | Maintained, documented, community |
| Do nothing | Compliance risk, lost data, duplication |

## Risk Factors

1. **Security incident**: Any breach (even unrelated) damages trust
2. **Feature creep**: Adding "helpful" features that increase data exposure
3. **Institutional resistance**: IT blocks installation
4. **Competitor with more resources**: Well-funded alternative emerges
5. **Changing regulations**: New privacy laws affect approach

## Next Steps

1. Develop website with clear value proposition and security emphasis
2. Create 2-minute explainer video showing the workflow
3. Write security whitepaper for IT/legal review
4. Build contact/onboarding flow that doesn't require account creation
5. Identify 5 beta labs for testimonials
