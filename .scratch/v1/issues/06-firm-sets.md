# 06: Firm sets

**What to build:** A student steers the pipeline by editing a plain firm lists file: closed firms, B-list, special and aliases. `bpe firm <name>` tells them, and every later gate, what state a firm is in and why. The same firm written three different ways resolves to one firm.

Port from: the old `firmset.py` (key, `same`, precedence) and the hand-kept `firms.md` format. Firm state the student writes lives in the plain file. The machine-learned firm fields (domain, ATS slug, hiring signal date) live in a `firms` table in the database.

**Blocked by:** 01 (Tracer), 02 (Profile)

**Status:** done

- [x] The firm lists file has sections `## closed`, `## B`, `## special` and `## aliases`, with one `- Name: reason` per line. A last-year list (company, role) and the first placement day date sit in the profile too.
- [x] Firm key: lowercase words minus stopwords (the, pvt, ltd, llp, inc, co, india, group, and, …), joined, with aliases applied.
- [x] Two names are the same firm when their keys are equal, or one name's words are a prefix of the other's, or both share a first word of 5+ chars that isn't generic (general, global, capital, first, united, national, international, american, indian, quant).
- [ ] State precedence: special > closed > campus > B > notice ("posted on campus portal this year") > last year. Campus sources here are the store's campus-channel applications, and the college plug-in adds grid and notice firms later. A `closed:rejected` campus application makes the firm closed, and a "not shortlisted" one makes it B. An off-campus rejection makes it closed.
- [x] A last-year firm whose roles all match the hardware/core pattern is C. Any other last-year firm is `protected` before the first placement day and C after it. A firm on no list is C with the reason "never on campus".
- [x] `bpe firm <name>` prints `state: reason`. `bpe firms <state>` lists the firms in that state. Both refuse with an `error:` line if the store isn't set up.
- [x] Tests cover: each state, alias variants, prefix matching, a short name not absorbing a longer different firm, and the state flipping on the first placement day (via the fake clock).

## Comments

**2026-12-01, agent:** Built `bpe firm <name>` and `bpe firms <state>` over `profile/firms.md` and the store's applications (cmd/bpe/firms.go), with tests through the entry point in cmd/bpe/firms_test.go. Three review rounds; every real finding fixed test-first.

Precedence is left unticked: the notice rung isn't built. Nothing records notices until the college plug-in (ticket 16), and the port maps a notice firm to B anyway ("posted on CDC this year"). Note added on ticket 16.

Decisions and differences from the port:
- The last-year list lives in firms.md under `## last year` (`- Firm: Role`, one line per role), and the first placement day is `placement_day` in details.toml. The port hard-coded DAY1 and read last year from a CSV.
- The port's `## priority` section is `## B`, as the ticket names it. An unknown section is an error, so an old heading can't silently drop firms.
- "The store isn't set up" means no `profile/bpe.db`: `bpe setup` now creates the store, and the firm verbs refuse without it rather than creating an empty one. `bpe check` also runs the firm verbs' reading once the other files are there.
- No `firms` table yet: no criterion here reads or writes the machine-learned fields. Ticket 11 writes them first; note added there.
- The `same` first-word rule also joins sister firms of one group; ticket-specified, kept with a ponytail note.
- Hardware/core roles: the port's words (whole words now), plus mechanical, chemical, metallurgy and aerospace; a role saying software or SDE is never hardware.
- Rejections read a closed application's note for reject / not selected / regret; off campus, "not shortlisted" also closes. A campus "not shortlisted" counts only once the row is closed. A skipped campus row stays campus, as in the port.
- A missing timezone is now an error for `bpe firm` and `bpe mail poll`; it used to mean UTC.
- Tests seed campus rows straight into the store (`campusApp`): no verb logs a campus application until ticket 18.

Review findings skipped:
- `AddApplication` ignores `Application.Channel` and writes `off`: documented; campus logging arrives with ticket 18.
- `bpe firms b` (lower case) refuses: the states are named as the usage line writes them.
- `bpe check` shows firm-list errors only once other problems are fixed: deliberate, so a missing details.toml or firms.md isn't reported twice.
