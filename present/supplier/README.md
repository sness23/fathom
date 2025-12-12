# Supplier Engagement Materials

Content for engaging data suppliers (research institutions, labs, scientists).

## Directory Structure

```
present/supplier/
├── README.md              ← You are here
├── docs/                  # Strategy & research documents
│   ├── 01-strategy-overview.md
│   ├── 02-website-best-practices.md
│   ├── 03-video-content-strategy.md
│   ├── 04-contact-onboarding.md
│   └── 05-trust-messaging-guide.md
├── website/               # Ready-to-use website content
│   ├── index.html         # Landing page
│   ├── security.html      # Security model page
│   └── faq.html           # FAQ page
├── video/                 # Video scripts
│   ├── hero-explainer-90s.md
│   └── full-demo-5min.md
├── email/                 # Email templates
│   └── templates.md
└── collateral/            # Print/PDF materials
    ├── one-pager-researchers.md
    └── one-pager-it-security.md
```

## Quick Start

### Preview Website Locally

```bash
cd present/supplier/website
python3 -m http.server 8000
# Open http://localhost:8000
```

### Key Files

| Need | File |
|------|------|
| Homepage copy | `website/index.html` |
| Security documentation | `website/security.html` |
| 90-second video script | `video/hero-explainer-90s.md` |
| Email to researchers | `email/templates.md` |
| One-pager for labs | `collateral/one-pager-researchers.md` |
| IT security summary | `collateral/one-pager-it-security.md` |

## Content Summary

### Website (Ready to Deploy)

- **index.html** — Landing page with hero, architecture diagram, trust comparison, quick start
- **security.html** — Deep security documentation with verification steps
- **faq.html** — Common questions organized by topic

### Video Scripts (Ready to Record)

- **hero-explainer-90s.md** — 90-second intro for homepage/social
- **full-demo-5min.md** — Complete workflow walkthrough with chapter markers

### Email Templates

- Welcome/getting started
- Security question responses
- IT review request responses
- Cold/warm outreach
- Conference follow-up
- Testimonial requests

### Collateral

- **one-pager-researchers.md** — Overview for lab members
- **one-pager-it-security.md** — Technical summary for IT review

## Core Messages

Every piece of content reinforces these messages:

1. **"Runs entirely on your machine"** — Local-first, no cloud dependency
2. **"Review every report before sharing"** — User controls what's sent
3. **"Open source—audit it yourself"** — Verifiable claims
4. **"One command to uninstall"** — Easy exit, no lock-in

## Tone Guidelines

- Peer-to-peer, not sales-y
- Technical accuracy over marketing hype
- Acknowledge legitimate concerns
- Provide verification steps for every claim
- Respect the reader's time and intelligence

## Next Steps

### Phase 1: Foundation
- [ ] Deploy website (static hosting)
- [ ] Record hero explainer video
- [ ] Set up support@fathom.science email

### Phase 2: Credibility
- [ ] Record full demo video
- [ ] Generate PDF versions of collateral
- [ ] Get first testimonials

### Phase 3: Outreach
- [ ] Identify target labs
- [ ] Conference submissions
- [ ] Community building (GitHub Discussions)
