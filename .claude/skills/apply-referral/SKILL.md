---
name: apply-referral
description: Find people at a firm on LinkedIn and draft short, true referral or guidance messages, queued for the student's approval. Use after applying to a role, or for a B-list firm.
---

# Ask for a referral

Input: a firm, and the role (job URL) if one was applied to.

## 1. Gate
`./bpe firm "<firm>"`. `closed`: stop. `special`: only its route.
`C`/`campus` before placement day: connection notes only, no asks.

## 2. Find people
Search LinkedIn (browser) for the firm: engineers in the target team,
recent IIT Kharagpur alumni there first, then the recruiter who posted the
job. Aim for up to 10 people per firm across days, never more than the
daily limits (`./bpe caps`). Note each person's name, title and profile
URL. Never collect anyone's personal phone or email.

## 3. Draft (one per person)
Write the draft to a file. Shape, from the playbook:
- **Connection note (invite, under 300 characters):** who I am, one real
  thing we share (KGP, their team's work), one line why I'm writing.
- **DM to a connection, open role:** name and college; one line on the
  relevant project or internship from the chosen CV; the job ID and link;
  a direct, polite ask whether they'd be open to referring me, offering
  the CV.
- **DM, long-term contact:** same opening, then a specific question about
  their team or roles. No ask yet.

Rules: plain words, no flattery ("hope you're well", "passionate",
"esteemed"), no claims beyond the CV, no FILL-ME values, one message per
person, never a follow-up before a week has passed.

## 4. Queue
`./bpe review add <invite|dm|inmail> "<firm>" "<profile URL>" <CV|-> "<who they are, why them>" <file>`.
Fix every `error:` line the checks print and re-queue.

The student sends approved LinkedIn messages by hand; record each with
`./bpe review sent <id>`.
