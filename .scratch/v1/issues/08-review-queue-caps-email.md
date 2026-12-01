# 08: Review queue, send limits and email channel

**What to build:** Nothing goes out without the student's yes. A draft is queued, checked, shown, approved and only then sent. This ticket builds that gate end to end for the first channel, email over SMTP, plus the daily send limits. It also creates the channel plug-in point: one folder, one registration line and one fake-sample test per channel. `bpe check` fails when a registered plug-in has no test.

Port from: the old `review` commands, `caps`, `approved()` and `smtp_send.py`. Replies, bounce retries and the bounce stop come in 09, because they need the mail store.

**Blocked by:** 04 (Profile git backups), 07 (Message checks)

**Status:** ready-for-agent

- [ ] `bpe review add <channel> <firm|-> <who> <CV|-> <why> <file>` runs the message checks. On any violation it prints the `error:` lines and queues nothing. Otherwise it prints `review N pending`.
- [ ] `bpe review approve|drop <ids>`. `bpe review edit <id> <file>`: the row stays pending, the original draft is kept, and the checks run again. `bpe review sent|failed <id> [why]` requires an approved row and logs a send.
- [ ] `bpe review` lists pending items as `[id] who · firm · channel · cv / why / text`, wrapped at 80 columns. `bpe review day [date]` shows draft vs final only where they differ.
- [ ] An unknown review subcommand is `error: no review command X` (fails closed). Acting on a non-pending row is `error: review N is <status>`.
- [ ] Review statuses: pending, approved, sent, dropped, failed.
- [ ] Limits: defaults are 20 new firms, 20 invites, 40 dms (InMail counts as dm) and 15 emails a day. `bpe caps` prints them, and `bpe caps <name> <n>` overrides one. Today's usage counts sends by channel, and failed sends count. A new firm is one whose first outreach send (invite, dm, inmail, email) is today. Forms and the college channel are excluded.
- [ ] `bpe send email <id> [--dry-run]` sends from the off-campus account over SMTP with TLS on port 465, using the password from secrets.
  - Requirements: an approved email review; first line `Subject:`; `who` contains an address; the CV PDF exists.
  - The CV is attached as `<First_Last>_CV.pdf`, built from the profile name. The sender display name comes from the profile.
  - `--dry-run` prints `would send:` with the headers and body.
- [ ] Refusals: a firm already cold-emailed; the email limit reached; the new-firm limit reached.
- [ ] On success the send is logged, an application is added (role `Cold email`, url `mailto:<addr>`, remarks `via email; review N`), and the profile backup runs. An SMTP error logs a failed send, with no retry.
- [ ] A channel registration file lists every channel. `bpe check` fails with a plain line naming any registered plug-in that has no test.
- [ ] Tests use a fake SMTP server in the fake world and cover: the full review lifecycle; "the daily send limit stops the next send"; failed sends counting toward limits; a second cold email to the same firm refused; the dry run; the missing-test check.

## Comments
