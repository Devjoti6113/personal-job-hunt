---
name: apply-outreach
description: Draft a cold email to a startup or small firm from an address it publishes, queued for the student's approval and sent with bpe send. Use for funded startups and B-list firms without an open listing that fits.
---

# Cold email one firm

## 1. Gate and target
- `./bpe firm "<firm>"`: stop on `closed`; `special` = its route only.
- Prefer funded startups paying roughly 5-15 LPA, found on Wellfound,
  YC's Work at a Startup, or funding news (see the playbook).
- Find an address the firm publishes itself: its careers, team or contact
  page, or the founder's or hiring manager's public profile. Never guess
  an address pattern. No address found: use `apply-referral` instead.

## 2. Draft
Write to a file. First line `Subject: <specific, under 8 words>`, then a
blank line, then the body:
- Line 1: who I am (name, IIT Kharagpur, degree, graduating 2027).
- Line 2-3: the one project or internship from the chosen CV that matches
  what the firm builds, with its real number.
- Line 4: a specific ask (a role, an intern slot, a 15-minute call).
- Sign-off with name, GitHub link (`./bpe get links.github`) and phone
  (`./bpe get phone`).
Under 120 words. No flattery, no life story, only CV facts.

## 3. Queue and send
`./bpe review add email "<firm>" "<Name> <address>" <CV> "<why this person>" <file>`.
After the student approves: `./bpe send <id> --dry-run` to show it, then
`./bpe send <id>`. `bpe` attaches the CV, logs the application, and
refuses a second cold email to the same firm and anything over the daily
limit.

Follow up once, a week later: draft it, queue it as channel `reply`, and
after approval the student sends it from Gmail in the same thread, then
`./bpe review sent <id>`. Then stop.
