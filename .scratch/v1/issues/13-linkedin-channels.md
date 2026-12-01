# 13: LinkedIn channels: DM, InMail and invite

**What to build:** An approved LinkedIn message goes out from the student's own logged-in browser tab. `bpe` checks the approval and the limits, then prints the JavaScript the agent runs in the tab. It then records the result, with screenshot proof, against the right person. Anything that isn't a confirmed `sent` counts as a failure and still uses up the limit.

Port from: the old `li_send.py`, `li_dm.js`, `li_invite.js` and `setup.sh` (the CV copy). The browser JavaScript stays untested, as in the spec.

**Blocked by:** 08 (Review queue), 10 (People)

**Status:** ready-for-agent

- [ ] DM, InMail and invite are each registered channel plug-ins with their own fake-sample test.
- [ ] `bpe send linkedin <id>` checks: an approved review on channel dm, inmail or invite; a `https://www.linkedin.com/in/…` URL in `who`; no CV on an invite; the channel's daily limit and the new-firm limit. It then prints `await (<js>)({name, text, cv})`.
- [ ] The DM snippet needs exactly one open thread whose header has the name, and an empty compose box. The CV upload must produce exactly one chip. It types, verifies the text, waits for Send, and confirms the message appears within 10 s. It returns `sent` or `failed:<why>`.
- [ ] The invite snippet checks the profile name and fails if an invite is already pending. It sends with a note and returns `sent` once Pending appears, or `failed: LinkedIn says: …`, with an 8 s timeout.
- [ ] `bpe send linkedin <id> --result '<ret>' [remarks] --screenshot <png>`:
  - `sent` requires the screenshot file to exist;
  - logs the send (InMail logged as dm);
  - adds or updates the people row: a new row gets `via DM|InMail|invite+note[ + CV] <date>`, an existing one gets `dm=<date>`;
  - runs the profile backup.
  Any other result is logged as failed.
- [ ] `bpe setup` copies each CV variant to a browser-uploadable folder in `profile/` as `<First_Last>_CV.pdf`, so the snippet can attach it.
- [ ] Tests cover (Go side only): each refusal, `sent` without a screenshot refused, a failed result counting toward the limit, and new vs existing people rows.

## Comments
