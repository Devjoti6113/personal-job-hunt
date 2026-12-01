# 09: Mail actions: auto-close, pending list, replies

**What to build:** After a poll, the tracker updates itself. A rejection closes the right application, a bounce closes the cold email, and an interview or test mail becomes a calendar event. `bpe mail pending` lists only the mail that needs the student, offers first, each with its next step. Replies go out from the account the mail came in on.

Port from: the old `close_rejected`, `close_bounced`, event creation, `pending`, `handled`, `mail`, and `smtp_send.py --reply` plus its bounce rules.

**Blocked by:** 05 (Mail polling), 08 (Review queue and email)

**Status:** ready-for-agent

- [ ] A new `rejection` with a known firm picks the open application whose role is named in the mail, else the firm's only open application. Exactly one candidate is set to `closed:rejected <d Mon>`, and the mail is marked handled. A named role that is already closed, or two candidates, changes nothing. "not shortlisted" never counts as a rejection.
- [ ] A `bounce` matches the addresses in the mail against `mailto:` applications. The first bounce at a firm sets `closed:email bounced`. The firm's second bounce sets `closed:founders on LinkedIn`.
- [ ] A `progress` mail with a firm and a parsed date adds an event: INTERVIEW if "interview" is in the subject, else TEST. There is no duplicate for the same company and start.
- [ ] `bpe mail pending` lists judgement classes (everything except sent, noise and ack), offers first. Each line is `id | class | firm (? if unknown) | sender | subject | thread | next step`. It prints `0` when empty. Next steps: offer means "tell the student now"; an unknown sender means "list it, log nothing"; progress with a date means `slot <start>`; a second bounce means "founders on LinkedIn"; otherwise the class default.
- [ ] `bpe mail handled <id>...|--upto <date>`. `bpe mail show <id>` prints the line, the snippet and a Gmail message-id search link.
- [ ] `bpe send email --reply <mail id>` needs an approved reply review. It sends from the account the mail arrived on, with the `Re:` subject, In-Reply-To and References. `A+B` attaches several CVs. No limits apply to replies.
- [ ] Cold-email retry: allowed once, only when the firm's sole `mailto:` application is `closed:email bounced`, at most one send exists, and the new address differs.
- [ ] Three bounces today refuse further email with a line telling the agent to stop and tell the student.
- [ ] Tests feed fake mail through the fake mailbox and cover: "a rejection email closes the right application"; a named closed role and two candidates changing nothing; first and second bounce; no duplicate event from a reminder; no event without a date; the pending order and format; reply headers; the retry rule; the three-bounce stop.

## Comments
