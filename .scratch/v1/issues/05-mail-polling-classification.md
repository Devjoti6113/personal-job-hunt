# 05: Mail polling and classification (riskiest)

**What to build:** During the day's loop, a student runs `bpe mail poll`. New mail from their accounts lands in the database, and each message is sorted into one of ten classes using rules kept in a data file. Nothing runs in the background.

Riskiest ticket: Go's standard library has no IMAP client, and the spec allows no new dependency. This ticket hand-writes the small IMAP subset needed (TLS login, read-only SELECT, UID SEARCH/FETCH, Gmail thread ids) and proves it against a scripted fake server.

Port from: the old `inbox_poll.py` and `rules.py` (`classify`, `when`). Do not port their real mail corpus: the samples are hand-written fakes.

**Blocked by:** 01 (Tracer), 02 (Profile)

**Status:** done

- [x] `bpe mail poll [account...]` (default: every account in the profile) connects over IMAP with TLS and a 60 s timeout. It uses the app password from the secrets file and selects `[Gmail]/All Mail` read-only. It fetches UIDs above that account's stored last UID, in batches of 50, with Gmail thread ids, and prints `<account> <n new>`.
- [x] The first run fetches from a since-date in the profile, not a hardcoded date. `--backfill` refetches everything since that date.
- [x] A UIDVALIDITY change stops that account with an `error:` line and doesn't advance its last UID.
- [x] Ingest: the body is plain text, or HTML with the tags stripped. The snippet is 300 chars and dates are stored as UTC. The `messages` table is keyed by (account, uid) and keeps thread id, message id, in-reply-to, sender, subject, snippet, date, class, firm and handled. A refetch inserts nothing new and re-classifies only unhandled rows.
- [x] The classifier is a pure function over sender, subject and body. The body is cut to its first 1000 and last 500 chars. It returns one of `sent`, `noise`, `ack`, `bounce`, `linkedin`, `placecom`, `rejection`, `progress`, `offer` or `human-asks`, using the old rule order (own address, bounce, LinkedIn, placement sender, job alert, noise domain or OTP subject, rejection with conditional clauses stripped, offer, human `Re:`, done subject, test/assessment/interview subject, ack subject, progress phrases, ack phrases, robot/newsletter, else `human-asks`).
- [x] Every phrase list, regex, noise domain, robot-sender pattern and placement sender lives in a mail rules data file in `profile/`. The example profile ships a working generic set. Adding a firm or phrase needs no Go change. Own addresses come from the details file.
- [x] A mail from a firm or person already in the store is never classed `noise` (fail toward pending).
- [x] Firm lookup: one logged firm whose name is a whole word in the sender or subject, or whose name without punctuation equals a sender-domain label. A hit contained in another hit is dropped, and two distinct firms give none. Skipped for `sent`, `bounce`, `linkedin` and `placecom`.
- [x] Date parsing returns the first date with a time, else the first date, after stripping forwarded and quoted headers. A year-less date more than 30 days before the sent date rolls to next year. Named time zones convert to the profile's time zone.
- [x] The IMAP client is tested against a scripted fake IMAP server on loopback: login, select, fetch since last UID, batches, UIDVALIDITY change.
- [x] A hand-written fake corpus covers all ten classes and every rule-order edge (noise-domain word boundaries, a known sender overriding noise, a job alert from a known firm, "test automation" not counting as progress, a conditional "if you are not selected" not counting as rejection) and must classify 100%.

## Comments

**Done (2026-12-01).** `bpe mail poll [--backfill] [account...]` speaks a
hand-written IMAP subset (LOGIN, EXAMINE, UID SEARCH, UID FETCH with
X-GM-THRID, LOGOUT) over TLS, stores mail in `messages`, and sorts each
mail with `classify`, a pure function over rules in
`profile/mail-rules.md`. Tests drive `bpe` against a scripted fake IMAP
server on loopback and a hand-written corpus at example domains.

Decisions:
- Rules file is markdown: `## section` then `- entry` lines, three kinds
  (phrases, senders, patterns). Patterns are RE2, so the port's
  lookarounds became plain alternations or a strip-then-match step
  (conditional clauses, "test automation").
- New `mailboxes` table holds each mailbox's UIDVALIDITY and last UID.
  Mail and mailboxes are keyed by the account's address, not the
  details field name, so renaming a field refetches nothing.
- New `start` column on `messages`: the parsed date of a progress mail,
  for ticket 09's calendar.
- `mail_since` is a details field; `bpe check` now requires it and
  `mail-rules.md`.
- The 60 s timeout is for silence: it restarts on every read and write,
  so a large batch is not cut off mid-transfer. The world carries it as
  `IMAPTimeout` so tests can shorten it. A batch failing after earlier
  ones were stored says how many were kept.
- The app password comes from `secrets.env` (ticket 02's secrets file).
- "Known" = a logged firm hit on the sender, or a sender already stored
  as `human-asks` (a person's mail waiting for a reply). Ack, progress
  and the like often come from no-reply robots, so they don't count.
  Ticket 10's people table replaces this proxy.
- Named zones convert to the profile's zone (IST added to the port's
  list). A year-less date lands from 30 days before the sent date to 335
  after, so a January mail naming late December means the one past; the
  ticket's "more than 30 days back rolls forward" still holds. A year
  must be 20xx, so "3 Jan, 1530 hrs" reads as a date, not the year 1530.
- HTML-only mail drops style, script and comment blocks, and block tags
  start lines so quoted header blocks are still found.

Differences from the port:
- "via linkedin" is checked on the sender and the subject.
- The noise senders shipped in the example profile are a generic set,
  not the author's own.
- Firm whole-word match stays case-sensitive in the logged casing, as in
  `rules.py`; the ticket is silent on case.

Review findings skipped, and why:
- Class names as bare strings, int rule kinds, classify's long parameter
  list (the ticket asks for a pure function), similar `from`/`wholeWord`
  loops, the batch loop shape: judgement calls, left as they read best.
- Date regexes stay in Go: they are parser machinery, not sorting rules.
- No recovery after a UIDVALIDITY change: the ticket asks only to stop
  with an error; recovery needs its own design (keep handled rows).
- A FETCH response with no literal is skipped: Gmail always sends
  `BODY[]` as a literal for a UID SEARCH hit.
- `[Google Mail]/All Mail` (old UK/DE accounts): the ticket names
  `[Gmail]/All Mail`; a LIST-based lookup can come when a student needs it.
- Batches hold 50 full mails in memory: fine at student mailbox sizes;
  fetch headers plus a text slice if one ever runs out of memory.
- Header charsets beyond UTF-8, ASCII and ISO-8859-1 stay encoded: the
  spec allows no dependency beyond stdlib and SQLite.
- "20xx hrs" right after a date still reads as a year: rare, and telling
  it apart needs a time-of-day guess.
- A newsletter once sorted `human-asks` stays there after a noise rule
  names it: the ticket fails toward pending; the student marks it handled.
