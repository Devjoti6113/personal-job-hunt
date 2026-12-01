---
name: plan-day
description: Run the day's off-campus job hunt end to end - check mail, fetch new roles from the job boards, apply to the ones that fit, queue referral asks and cold emails for approval, and send what was approved. Use when the student says /plan-day, "run the pipeline", or "do today's applications".
---

# Plan the day

Run every step in order from the project folder. Use `./bpe` (`bpe.exe` on
Windows). Say one line per step; don't narrate.

## 0. Load the rules
Read `playbook/offcampus.md` and `profile/lessons.md` in full. They decide
every judgement call below. Never act against them.

Hard rules, always:
- **Nothing goes out without the student's yes.** Every email, DM, invite,
  InMail and form submission goes through `bpe review add`, and waits for
  `bpe review approve`. Only the student approves, in chat, item by item
  or "approve all".
- **Only true claims.** Every fact in a message or form comes from
  `profile/cv/<CV>.txt`, `bpe get`, `bpe answer`, or `profile/stories.md`.
  A value starting `FILL-ME` is unknown: ask, never guess.
- **One application per role, one CV, one email and phone.** `bpe` refuses
  repeats; never work around it.
- **Respect firm lists.** Run `bpe firm <name>` before touching a firm.
  `closed` = never. `special` = only the route named. `C`/`campus` before
  placement day = connect only, no asks.

## 1. Setup check
`./bpe check`. Missing mail passwords are fine (skip step 2 and email
sends, and say so once). Anything else wrong: stop and report it.

## 2. Mail
`./bpe mail poll`. List anything classed offer, progress or human-asks
first, with the next step for each. Update the tracker for rejections.

## 3. New roles
`./bpe jobs fetch`, then `./bpe jobs`. For each new job, use the
`apply-offcampus` skill to decide fit and prepare the application.
Stop after 15 applications prepared in one run.

## 4. Referrals and outreach
For the firms applied to today, and for `## B` firms in `profile/firms.md`,
use `apply-referral` (LinkedIn asks) and `apply-outreach` (cold email).
Every draft goes in with `bpe review add`.

## 5. Review
Show `./bpe review` to the student. Wait for their decisions. Then:
- `./bpe review approve <ids>` / `drop <ids>`, or `edit <id> <file>` with
  their changes.
- Emails: `./bpe send <id>` for each approved one (`--dry-run` first if the
  student asks to see it).
- DMs, invites, InMails: the student sends these by hand on LinkedIn
  (automating LinkedIn breaks its terms and risks the account). Give them
  the text and the profile link, then `./bpe review sent <id>` once they
  say it's sent.
- Forms: submit only after the student's yes for that form, then
  `./bpe jobs applied <job> <CV>`.

`./bpe caps` shows today's sends against the limits. Never raise a limit
unless the student asks.

## 6. Close the day
- Print: applied today, queued, sent, waiting on the student, and anything
  blocked (with why).
- Lessons: add at most 3 bullets to `profile/lessons.md` with evidence
  from today, and bump counts of lessons that helped or misled.
- End with `Caught up as of HH:MM` or `Not caught up: <source>, <why>`.
