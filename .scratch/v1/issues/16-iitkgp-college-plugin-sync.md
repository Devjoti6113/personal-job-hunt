# 16: IIT Kharagpur college plug-in: portal sync and `/oncampus`

**What to build:** A student who sets `college` to IIT Kharagpur runs `bpe setup`, and `/oncampus` appears in Claude Code. During the day, a receiver catches one dump of the placement portal posted from the student's logged-in tab. Every role they applied to on the portal shows up as a campus application. College code lives in one college folder, and shared code never depends on it.

Port from: the old `cdc_sync.py` (receive, the sync of grid rows, dates) and `erp.js` (sync mode, grid part), plus the `apply-cdc` skill markdown. This ticket moves the skill into the college folder as `/oncampus`, changing only script calls, profile lookups and paths.

**Blocked by:** 06 (Firm sets), 09 (Mail actions, for events), 10 (People, for tasks and `where`)

**Status:** ready-for-agent

- [ ] College plug-in point: one folder per college, one registration line, and its own fake-sample test. All colleges are compiled in, and the profile's `college` field picks one. An unknown college is an `error:` line.
- [ ] `bpe check` fails if any shared package imports a college package.
- [ ] `bpe setup` links the chosen college's `/oncampus` skill into the project's skills folder, idempotently. It replaces a link to another college.
- [ ] `bpe oncampus receive` serves on 127.0.0.1 on a port from the college config.
  - GET `/erp.js` returns the portal script with its config prepended (mode, port, last notice id, applied firms, todo).
  - It accepts exactly one POST. The Origin must be the portal origin, else 403. It sends the CORS and Private-Network headers.
- [ ] The dump is saved under `profile/`, never in the home folder. Downloaded attachments are deleted after processing, because they hold other students' data. `--dump <dir>` replays a saved dump.
- [ ] Sync: grid rows marked applied but not logged become campus applications with cv `?`. Campus firms and grid firms are stored, so firm sets see them. The sync time is recorded for `bpe where`.
- [ ] The portal script refuses to run on any page but the student portal page, never types, and posts `{error}` on any failure. (Not tested, per the spec.)
- [ ] The portal date parser handles run-together text, ISO dates, a time written before the date, and "am" inside words.
- [ ] Fake-sample tests in the college folder cover: the origin check, a single POST only, grid rows becoming applications, firm sets picking up campus firms, attachments deleted, the date parser cases, and an assertion that the portal script contains no typing calls.

## Comments

**2026-12-01, from ticket 06:** Firm sets have no notice rung yet (special > closed > campus > B > notice > last year). Add it here when notices are synced: the port maps a notice firm to state B with the reason "posted on CDC this year". cmd/bpe/firms.go `loadFirmSets` is where campus sources feed the lists.
