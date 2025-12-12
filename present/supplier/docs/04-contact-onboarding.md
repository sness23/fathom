# Contact & Onboarding Best Practices

## Philosophy

For a privacy-focused tool, the contact and onboarding experience must reflect the product values:
- **Minimal data collection**: Don't ask for information you don't need
- **Transparency**: Be clear about why you're asking for anything
- **User control**: Let them engage on their terms
- **No friction for trial**: Remove barriers to trying the tool

## Contact Methods (Ranked by Trust)

### 1. GitHub Issues/Discussions (Highest Trust)

**Why it works:**
- Public, auditable communication
- Shows responsiveness
- Builds community
- No email required

**Implementation:**
- Enable GitHub Discussions for questions
- Use Issues for bug reports and features
- Respond within 24 hours
- Pin common questions

### 2. Email (Simple, Direct)

**Why it works:**
- Familiar to everyone
- Low commitment
- Allows detailed questions

**Implementation:**
- Simple mailto: link (no form)
- Clear expectations: "We typically respond within 2 business days"
- Dedicated address: support@fathom.science or hello@fathom.science

**What NOT to do:**
- No "sales@" address (scientists won't email sales)
- No "request a demo" as primary contact method
- No requirement to specify "reason for contact"

### 3. Contact Form (If Necessary)

If a form is required (e.g., for routing), keep it minimal.

**Minimal Form:**
```
Email: [required]
Message: [required]

[Send]
```

**Maximum Acceptable Form:**
```
Email: [required]
I am a: [Researcher / IT Admin / Other]  [optional]
Message: [required]
Institution: [optional]

[Send]
```

**Never include:**
- Phone number (required)
- Company size
- Budget
- "How did you hear about us"
- Job title
- Multiple required dropdowns

### 4. Community Chat (Optional)

**Options:**
- Matrix/Element (privacy-focused)
- Discord (more familiar but less private)
- Slack (common but requires account)

**Recommendation:**
Start with GitHub Discussions. Add chat only if community grows.

## Onboarding Flow

### Principle: Value Before Commitment

Users should get value from Fathom before we ask for anything.

```
DOWNLOAD → INSTALL → SCAN → SEE VALUE → [optional: create account, send reports]
     │         │        │         │
     └─────────┴────────┴─────────┴── No account required
```

### Self-Service Onboarding (Primary Path)

**Step 1: Download**
- Direct download link
- No registration required
- Clear checksums for verification

**Step 2: Install**
- Single command: `make install` or binary copy
- No dependencies beyond Go (for build)
- No daemon/service registration required

**Step 3: Initialize**
- `fathom init`
- Interactive prompts with sensible defaults
- Creates local config only
- No server communication

**Step 4: First Scan**
- `fathom scan`
- Immediate feedback (progress indicator)
- Results stored locally

**Step 5: See Value**
- `fathom status` shows summary
- `fathom report generate && fathom report show`
- User sees exactly what would be shared

**Step 6: Optional Server Connection**
- Only if user wants to send reports
- Can still be used entirely locally
- Server URL configurable (self-hosted option)

### Guided Onboarding (For Institutions)

For labs or facilities that want hand-holding:

**Option A: Documentation**
- Step-by-step guide for lab managers
- IT deployment guide
- Video walkthrough

**Option B: Office Hours**
- Weekly 30-minute video call (open to anyone)
- No appointment required, just show up
- Screen sharing for troubleshooting
- Record and post (with permission)

**Option C: Dedicated Support**
- For large institutions only
- Scheduled call with screen sharing
- Walk through first installation together
- Help with IT security review

## Account Creation (If/When Required)

If accounts are ever needed (e.g., for a web dashboard), design carefully:

### Minimal Account

**Required:**
- Email address

**Optional (collected later):**
- Institution (for grouping)
- Role (for communication preferences)

**Not collected:**
- Name (unless they want attribution)
- Phone
- Address
- Payment info (until actually needed)

### Magic Link Authentication

Recommended over passwords:
- No password to remember/leak
- Email verification built-in
- Simpler implementation
- Lower friction

**Flow:**
```
1. User enters email
2. Email contains one-time link
3. Click link → logged in
4. Session persists via token
```

### Alternative: GitHub OAuth

For technical users:
- Already have GitHub accounts
- No new password
- Trusted authentication provider
- Links to their open source identity

## Email Communication

### When to Email

**Do email:**
- Response to their inquiry
- Critical security updates
- Major version releases (if opted in)

**Don't email:**
- Marketing newsletters (unless explicitly requested)
- Feature announcements (unless requested)
- "We miss you" re-engagement
- Partner promotions

### Email Preferences

If sending any non-essential email, provide granular controls:

```
Email Preferences:
[ ] Security advisories (recommended)
[ ] Major release announcements
[ ] Monthly digest of new features
[ ] Community highlights
```

Default all optional emails to OFF.

### Email Design

- Plain text preferred (or very simple HTML)
- No tracking pixels
- Clear unsubscribe in every email
- From a real person's name when possible

## Forms and Data Collection

### General Rules

1. **Ask why before what**: Before adding a field, ask "What will we do with this?"
2. **Optional by default**: Only require what's truly necessary
3. **Explain collection**: Brief note on why you're asking
4. **Local storage first**: Don't send to server unless necessary

### Feature Request Form

```
What feature would help you?
[Text area]

What are you trying to accomplish?
[Text area - optional]

Email (so we can follow up):
[Email - optional]

[Submit]
```

### Bug Report Form

Prefer GitHub Issues, but if needed:

```
What happened?
[Text area]

What did you expect?
[Text area]

Fathom version: [auto-detect if possible]
OS: [auto-detect if possible]

[Attach logs - optional]

Email:
[Email - optional]

[Submit]
```

### IT Security Review Request

For institutional evaluation:

```
Institution name:
[Text - required, for context]

Your role:
[Dropdown: IT Security / Compliance / Research Admin / Other]

What information do you need?
[ ] Security whitepaper
[ ] Architecture documentation
[ ] Compliance questionnaire (SIG/CAIQ)
[ ] Call with technical team
[ ] Code review access

Email:
[Email - required]

Additional questions or requirements:
[Text area - optional]

[Submit]
```

## Reducing Friction: Anti-Patterns to Avoid

### Don't Do This

1. **Gated downloads**
   - Bad: "Enter email to download"
   - Good: Direct download link

2. **Required demos**
   - Bad: "Schedule a demo to get started"
   - Good: Self-service trial, optional demo

3. **Complex forms**
   - Bad: 10 fields to ask a question
   - Good: Email address + message

4. **Forced accounts**
   - Bad: Create account before first scan
   - Good: Account only for server features

5. **Unclear next steps**
   - Bad: "Thanks, we'll be in touch"
   - Good: "Check your email for next steps" / immediate response

6. **Slow responses**
   - Bad: 5-day response time
   - Good: Auto-acknowledge immediately, human response within 48 hours

## Measuring Onboarding Success

### Metrics

| Metric | Target | How to Measure |
|--------|--------|----------------|
| Download to install | >70% | Compare downloads to first scans |
| Install to first scan | >80% | Telemetry (opt-in) or surveys |
| First scan to report | >60% | Telemetry (opt-in) or surveys |
| Contact response time | <24 hours | Support metrics |
| Issue resolution time | <1 week | GitHub metrics |

### Qualitative Feedback

- Exit surveys for abandoned installs
- Post-install survey (very short, optional)
- User interviews (quarterly)
- Monitor GitHub discussions for friction points

## Sample Onboarding Email

If email confirmation is required:

```
Subject: Welcome to Fathom

Hi,

Thanks for your interest in Fathom. Here's everything you need to get started:

QUICK START
-----------
1. Download: https://fathom.science/download
2. Install: make install (or copy binary)
3. Initialize: fathom init --path /your/data
4. Scan: fathom scan
5. Review: fathom report show

That's it. No account required. Everything runs locally.

QUESTIONS?
----------
- Documentation: https://fathom.science/docs
- GitHub Discussions: https://github.com/org/fathom/discussions
- Email: support@fathom.science

SECURITY INFO
-------------
Fathom runs entirely on your machine. Reports contain only aggregate
metadata. Review our security model: https://fathom.science/security

--
The Fathom Team

Unsubscribe: [link]
```

## Implementation Checklist

### Phase 1: Launch
- [ ] Direct download links (no registration)
- [ ] mailto: link for support
- [ ] GitHub Issues enabled
- [ ] GitHub Discussions enabled
- [ ] Auto-response for email inquiries

### Phase 2: Growth
- [ ] Simple contact form
- [ ] Office hours (weekly)
- [ ] IT security request form
- [ ] FAQ based on common questions

### Phase 3: Scale
- [ ] Account system (if needed)
- [ ] Magic link authentication
- [ ] Email preferences center
- [ ] Community chat (if demand)
