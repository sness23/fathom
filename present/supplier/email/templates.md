# Email Templates

Ready-to-use email templates for supplier engagement. All templates are plain text—no HTML styling.

---

## Welcome / Getting Started

**Subject:** Getting started with Fathom

```
Hi,

Thanks for your interest in Fathom. Here's everything you need to get started:

QUICK START
-----------
1. Download: https://fathom.science/download
2. Build: make install
3. Initialize: fathom init --path /your/data
4. Scan: fathom scan
5. Review: fathom report show

That's it. No account required. Everything runs locally.

USEFUL LINKS
------------
- Documentation: https://fathom.science/docs
- Security model: https://fathom.science/security
- Source code: https://github.com/sness23/fathom

QUESTIONS?
----------
- GitHub Discussions: https://github.com/sness23/fathom/discussions
- Email: support@fathom.science

--
The Fathom Team

P.S. Fathom runs entirely on your machine. Reports contain only aggregate
metadata—never file contents or names. Review our security documentation
if you'd like to verify this yourself.
```

---

## Response to Security Questions

**Subject:** Re: Security questions about Fathom

```
Hi [NAME],

Thanks for the thoughtful questions. Security scrutiny is exactly the right
approach for any tool that touches your data.

Let me address your questions:

> [PASTE THEIR QUESTION 1]

[ANSWER]

> [PASTE THEIR QUESTION 2]

[ANSWER]

ADDITIONAL RESOURCES
--------------------
- Security documentation: https://fathom.science/security
- Architecture diagram: https://fathom.science/security#architecture
- Source code (scanner): https://github.com/sness23/fathom/blob/main/internal/scanner/scanner.go
- Source code (reports): https://github.com/sness23/fathom/blob/main/internal/report/report.go

HOW TO VERIFY
-------------
If you'd like to verify our claims yourself:

1. No network during scan:
   Run `tcpdump -i any` while running `fathom scan`—zero packets.

2. Report contents:
   Run `fathom report show` to see the exact JSON before sending.

3. Complete removal:
   Run `fathom uninstall` and verify ~/.config/fathom and ~/.local/share/fathom are gone.

Happy to schedule a call if you'd like to walk through the code together.

Best,
[YOUR NAME]
```

---

## IT Security Review Request Response

**Subject:** Re: Security review request for Fathom

```
Hi [NAME],

Thanks for reaching out about evaluating Fathom for [INSTITUTION]. I'm happy
to provide whatever documentation your security team needs.

DOCUMENTATION AVAILABLE
-----------------------
1. Security model overview: https://fathom.science/security
2. Source code: https://github.com/sness23/fathom (fully open source)
3. Architecture documentation: [attached or linked]

COMMON SECURITY QUESTIONNAIRE ANSWERS
-------------------------------------
- Data storage: Local only (~/.local/share/fathom/), 0600 permissions
- Network activity: None except explicit `fathom report send` command
- Authentication: Ed25519 signatures on reports
- Encryption: Reports transmitted over HTTPS; local data not encrypted (relies on filesystem permissions)
- Dependencies: Standard Go libraries only, no third-party services
- Telemetry: None

DEPLOYMENT OPTIONS
------------------
Fathom can run:
- Fully air-gapped (no network, reports stay local)
- With self-hosted server (you control the infrastructure)
- With our hosted service

NEXT STEPS
----------
I can provide:
- Completed SIG or CAIQ questionnaire
- Call with your security team
- Code walkthrough session

What would be most helpful for your review process?

Best,
[YOUR NAME]
```

---

## Outreach to Lab (Cold)

**Subject:** Quick question about your data organization

```
Hi [NAME],

I came across your lab's work on [SPECIFIC TOPIC] and had a question about
how you manage your structural data.

We built an open-source tool called Fathom that helps labs catalog their
crystallography and cryo-EM data. It runs locally and only generates
aggregate summaries (file counts, sizes, types)—never touches file contents.

Would be curious if data organization is something your lab thinks about,
or if you've solved it another way.

No pitch—genuinely interested in how different labs handle this.

Best,
[YOUR NAME]

P.S. Tool is here if you're curious: https://github.com/sness23/fathom
```

---

## Outreach to Lab (Warm / Referral)

**Subject:** [REFERRER NAME] suggested I reach out

```
Hi [NAME],

[REFERRER NAME] mentioned you might be interested in a tool we built for
cataloging scientific data.

Fathom is an open-source CLI that indexes your crystallography, cryo-EM,
and sequence data locally. It generates privacy-preserving reports—just
file counts and types, never contents.

Key points:
- Runs entirely on your machine (no cloud)
- You review every report before sharing
- One command to uninstall
- Open source: https://github.com/sness23/fathom

Would a 5-minute demo be useful? Or I'm happy to just send you the
download link if you'd rather try it yourself.

Best,
[YOUR NAME]
```

---

## Follow-up After Demo/Trial

**Subject:** Following up on Fathom

```
Hi [NAME],

Just wanted to check in after our conversation [last week / at the conference].

Did you get a chance to try Fathom on your [crystallography / cryo-EM] data?
Happy to help if you ran into any issues.

If you haven't had time, totally understand—the quick start is:

  fathom init --path /your/data
  fathom scan
  fathom report show

Let me know if you have questions.

Best,
[YOUR NAME]
```

---

## Response to "Our IT Won't Approve This"

**Subject:** Re: IT approval for Fathom

```
Hi [NAME],

Completely understand—IT approval is often the longest part of evaluating
any new tool.

We've put together documentation specifically for IT security reviews:

1. Security model: https://fathom.science/security
2. No network calls during scanning (verifiable with tcpdump)
3. Open source code for audit
4. Runs as a normal user process (no root required)
5. Can run completely air-gapped

I'm also happy to:
- Join a call with your IT team
- Complete your security questionnaire (SIG, CAIQ, or custom)
- Provide a code walkthrough

What would be most helpful for getting IT comfortable?

Best,
[YOUR NAME]
```

---

## Conference Follow-up

**Subject:** Good to meet you at [CONFERENCE]

```
Hi [NAME],

Good to meet you at [CONFERENCE NAME] yesterday. Thanks for chatting
about [TOPIC DISCUSSED].

As promised, here's the link to Fathom:
https://github.com/sness23/fathom

Quick overview:
- Catalogs your scientific data locally
- Generates reports with file counts/types (never contents)
- You review everything before sharing
- Open source, one command to uninstall

The 2-minute video gives a good overview: [VIDEO LINK]

Let me know if you have questions or want to set up a call.

Best,
[YOUR NAME]
```

---

## Testimonial Request

**Subject:** Would you share your experience with Fathom?

```
Hi [NAME],

Thanks for using Fathom at [LAB/INSTITUTION]. It's great to hear it's been
helpful for [SPECIFIC USE CASE THEY MENTIONED].

We're building out case studies and testimonials to help other labs
understand how Fathom works in practice. Would you be willing to share
a brief quote about your experience?

Something like:
- What problem Fathom solved for you
- How long it took to get started
- Any concerns you had initially and how they were addressed

Even 2-3 sentences would be valuable. Happy to draft something based on
our conversations if that's easier.

No pressure either way—just let me know.

Best,
[YOUR NAME]
```

---

## Newsletter / Update (Use Sparingly)

**Subject:** Fathom [VERSION] released

```
Hi,

Fathom [VERSION] is now available with [MAIN FEATURE].

WHAT'S NEW
----------
- [Feature 1]: [One-line description]
- [Feature 2]: [One-line description]
- [Bug fix]: [One-line description]

Full changelog: https://github.com/sness23/fathom/releases/tag/v[VERSION]

UPGRADE
-------
  make build && make install

or download the binary: https://fathom.science/download

--
The Fathom Team

---
You're receiving this because you opted into Fathom updates.
Unsubscribe: [LINK]
```

---

## GUIDELINES

### Do
- Keep emails short
- Include verification steps when discussing security
- Offer multiple engagement options (call, async, self-service)
- Respect time constraints

### Don't
- Use marketing language ("revolutionary", "best-in-class")
- Promise features that don't exist
- Follow up more than twice without a response
- CC multiple people without reason

### Response Time Targets
- General questions: 24 hours
- Security questions: Same day
- IT review requests: Same day
- Bug reports: Same day acknowledgment
