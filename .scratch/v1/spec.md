# Spec: begging-pipeline-for-employment v1

Status: ready-for-agent

## Problem Statement

A final-year student hunting for a job applies through four routes at once: the college's on-campus placement portal, off-campus job boards and application forms, cold emails to small firms, and referral requests on LinkedIn. Each route has its own forms, its own follow-ups and its own inbox noise. Done by hand, it eats whole days. The worst part is repeating yourself: typing the same answers, re-checking whether you already applied, and digging for the reply that matters.

The author built a pipeline of Claude Code skills and scripts that runs this daily. It works, but it can't be shared:

- **Personal data is welded into the code.** Name, emails, phone, CGPA and CV facts are typed into skills and scripts.
- **Paths are hardcoded** to one folder on one laptop.
- **It depends on a macOS background job** that nothing uses any more.
- **It is about 20 loose scripts**, each with its own flags.
- **The on-campus logic is IIT Kharagpur only**, mixed in with everything else.

Friends who want the same pipeline have no clean way to get it, fill in their own details, adapt it to their college, or contribute improvements back.

## Solution

A public, MIT-licensed GitHub template repository that is a ready project folder. A student clicks "Use this template", makes a private copy, puts it anywhere on their machine, and fills in a `profile/` folder with their own details. Then they run `/plan-day` in Claude Code each day.

The repository has three parts:

- **The skills.** The current skills, unchanged in logic and wording.
- **One small command, `bpe`.** A single Go binary that does everything the old scripts did.
- **College plug-ins.** IIT Kharagpur on-campus comes first, and another college is one new folder.

Personal data lives only in the gitignored `profile/` folder. The rules the author used to give the agent by hand are enforced as automatic checks, so the code stays clean as contributors add to it.

This repository becomes the only real code. The author's own setup moves onto it later (see Further Notes).

## User Stories

### A student using it

1. As a student, I want to create my own private copy from a template, so that my personal details never end up in a public repository.
2. As a student, I want to put the folder anywhere on my machine, so that I don't have to match someone else's directory layout.
3. As a student, I want to download one prebuilt `bpe` binary for my OS, so that I don't need to install a language toolchain to use the pipeline.
4. As a student, I want one setup document that tells me exactly which files to fill in (my details, CVs, answers, stories, firm lists), so that I can get running in one sitting.
5. As a student, I want an example profile that shows the shape of every file, so that I fill in mine without guessing the format.
6. As a student, I want my name, emails, phone, links, date of birth, CGPA, degree and roll number in one small file, so that I edit them in one place.
7. As a student, I want my saved application answers in a plain text file, so that I can read and edit them in any editor.
8. As a student, I want the agent to look up one answer at a time instead of reading the whole file, so that each lookup costs few tokens.
9. As a student, I want new answers the agent learns to be appended to my answers file, so that I never type the same answer twice.
10. As a student, I want my passwords (such as the Gmail app password) kept in a separate gitignored file, so that they can't leak with the rest of my profile.
11. As a student, I want applications, sends, reviews and mail kept in a database inside my profile folder, so that the whole setup moves with the folder.
12. As a student, I want the option to keep my profile folder as its own private git repository that `bpe` commits to after each write, so that my data is backed up with history.
13. As a student, I want to pick my college in my profile, so that the right on-campus plug-in runs.
14. As a student, I want `bpe setup` to make my college's on-campus skill available to Claude Code, so that `/oncampus` works without manual linking.
15. As a student, I want `bpe check` to tell me plainly what is missing or wrong in my setup, so that I can fix it before running the pipeline.
16. As a student, I want `/plan-day` to drive the day's work across all routes, so that I start each day with one command.
17. As a student, I want mail checked on demand during the day's loop, so that nothing has to run in the background.
18. As a student, I want every outgoing email, DM, invite, InMail and form submission queued for my review first, so that nothing goes out in my name without my yes.
19. As a student, I want the pipeline to refuse to apply twice to the same role, so that I don't look careless to a firm.
20. As a student, I want message checks to block flattery, filler, placeholders and claims that aren't on my CV, so that every message is plain and true.
21. As a student, I want rejection and offer emails matched to the right application automatically, so that my tracker stays correct without manual bookkeeping.
22. As a student, I want off-campus jobs pulled from the job boards firms actually use (Greenhouse, Lever, Ashby), so that I see roles without browsing each careers page.
23. As a student, I want daily send limits per channel, so that my accounts don't get flagged for bulk activity.
24. As a student on Linux, I want the same pipeline to work as on a Mac, so that my OS doesn't decide whether I can use it.
25. As a student, I want a plain-words warning that automating LinkedIn breaks its terms and can get an account restricted, so that I choose with my eyes open.
26. As a student, I want a light, funny reminder to keep my copy private, so that I remember not to hand my life story to whoever is watching.

### A student adapting it

27. As a student, I want a Customization section that shows how to change the skills' wording and rules, so that the pipeline fits my targets.
28. As a student, I want my firm lists (closed, priority, special) in a plain file, so that I steer the pipeline without touching code.
29. As a student, I want the mail rules (which sender means rejection, offer or test) in a data file, so that I add a firm without writing Go.
30. As a student targeting different roles, I want to name my own CV variants, so that the pipeline attaches the right CV for each job.
31. As a student at another college, I want to copy the IIT Kharagpur on-campus folder and adapt it, so that my college's portal works too.

### A contributor

32. As a contributor, I want a short guide with three recipes (add a college, add a board, add a channel), so that I know exactly where new code goes.
33. As a contributor, I want every addition to have the same shape (one folder, one registration line, one fake-sample test), so that I can copy an existing one and change it.
34. As a contributor, I want `bpe check` to fail when my plug-in has no test, so that I find out before review.
35. As a contributor, I want a check that stops shared code from depending on any one college, so that the core stays usable for every college.
36. As a contributor, I want a check that rejects absolute home paths, so that the folder keeps working wherever it lives.
37. As a contributor, I want a check that rejects real email addresses and phone numbers outside the example profile and the allowed fake samples, so that nobody's personal data lands in the public repository.
38. As a contributor, I want tests that run `bpe` the way a user does, against fake samples, so that I can change internals freely as long as behaviour holds.
39. As a contributor, I want all checks to run in CI on every pull request on Mac and Linux, so that a broken change can't merge.
40. As a contributor, I want to build `bpe` with the standard Go toolchain and no extra steps, so that getting started takes minutes.

### The maintainer

41. As the maintainer, I want each repeated correction I give the agent turned into a check, so that I review less over time.
42. As the maintainer, I want releases to attach prebuilt binaries automatically, so that shipping a version is one tag.
43. As the maintainer, I want the repository's history to contain none of my personal data, including commit author emails, so that it is safe to keep public.

## Implementation Decisions

### Shape of the repository

- **A ready project folder.** Opening Claude Code in it loads the skills as project skills. `profile/` and `days/` are gitignored, and an example profile is committed beside them.
- **Paths.** Every path is resolved relative to the folder. Nothing assumes a home-directory location.
- **Template repository.** It is a public GitHub template repository under the MIT license. Commits use a GitHub noreply author address.

### Skills

- **Unchanged.** The current skills keep their logic and wording: plan-day, apply-answer, apply-form, apply-headhunters, apply-inbox, apply-offcampus, apply-outreach, apply-referral, and the shared reference docs.
- **Only three changes:**
  - Script calls become `bpe` verbs.
  - The author's details become profile lookups.
  - Paths become relative.
- **On-campus.** The on-campus skill (formerly apply-cdc) moves into the IIT Kharagpur college folder and is invoked as `/oncampus`. Each college ships its own `/oncampus`.

### The `bpe` command

- **Language and libraries.** One Go binary, using the standard library plus a pure-Go SQLite driver (`modernc.org/sqlite`) and nothing else.
- **One entry point.** It takes the arguments, an output stream, and a "world": the network, the mailbox, the clock, and the profile folder. The real binary passes the real world, and tests pass a fake one.
- **Verbs.** There is one verb per old script or store command: logging applications, the review queue, sending email, polling mail, firm sets, message checks, boards, forms, LinkedIn sends, cover letters, the review page, `setup`, `check`, `get` and `answer`. Exact verb names are settled per ticket, keeping today's store command names where they exist.
- **Lookups.** `bpe get <field>` returns one profile field. `bpe answer <topic>` returns the matching saved answer, and `bpe answer add` appends one.
- **Backups.** When the profile folder is a git repository, `bpe` commits there after each write (replacing the old commit script).
- **No background process.** The macOS background job is dropped, and mail is polled on demand.

### Data

- **One home for each kind of data.**
  - **Things a person writes** are plain files in `profile/`: personal details (TOML), answers, stories, lessons, firm lists, CV PDFs and their extracted text. The file is the only copy, and there is no database-to-markdown export.
  - **Things the machine records** live in a SQLite database in `profile/`: applications, sends, reviews and mail.
  - **Secrets** live in a gitignored env file in `profile/`.
- **CV text.** It is extracted from the PDFs with `pdftotext`, which is a documented requirement.

### Plug-in points

There are four plug-in points. Each code plug-in is one folder, one line in a registration file, and its own fake-sample test.

- **College.** On-campus portal sync, notices and applying. The college is chosen by the profile's `college` field, and all colleges are compiled into the binary. IIT Kharagpur is the first. `bpe setup` links the chosen college's skill into the skills location.
- **Board.** A source of off-campus jobs: Greenhouse, Lever and Ashby, plus the careers-page probe.
- **Channel.** A way a message goes out: email over SMTP, LinkedIn DM, invite and InMail, and form submission.
- **Skill.** A markdown folder.

Mail classification rules are data, not code.

### Checks

`bpe check` runs these locally, and CI runs them on every pull request on macOS and Linux:

- formatting and `go vet`;
- all tests;
- no absolute home paths;
- no real email addresses or phone numbers outside the example profile and allowlisted fake domains;
- shared code never imports a college package;
- every registered plug-in has a test.

The guiding rule comes from Lauren Tan's talk on building codebases for agents: a correction given to the agent twice becomes a check, not a sentence in a prompt.

### Distribution

A GitHub Action builds `bpe` for macOS and Linux (and Windows, untested) on each release tag and attaches the binaries to the Release. Contributors build from source with the standard Go toolchain.

### Docs

- **README.** What it is, who it's for, the plain-words LinkedIn warning, the supported platforms, and a link to SETUP.
- **SETUP.** Make a private copy from the template, fill in the profile (details, CVs, answers, date of birth), add secrets, run `bpe setup` and `bpe check`, then `/plan-day`. It includes the funny keep-it-private note.
- **Customization.** Editing skills, firm lists and mail rules, CV variants, and adapting a college.
- **CONTRIBUTING.** The three recipes, and the pull-request flow: CI must pass and the maintainer reviews.
- **LICENSE.** MIT.

## Testing Decisions

- **One seam.** Every test calls `bpe`'s single entry point with arguments and a fake world, the way a user would run a command. It then asserts on what was printed and what landed in the database. Tests never reach into internal functions.
- **What makes a good test.** It checks behaviour a user would notice, for example:
  - "a rejection email closes the right application";
  - "a second apply to the same role is refused";
  - "a message with a claim not on the CV is blocked";
  - "the daily send limit stops the next send".
- **Fake samples only.** Fake samples are written by hand (made-up people at example domains), with no real inbox, portal or LinkedIn data. Each plug-in carries its own samples next to its code.
- **Under test.** The store (applications, review queue, sends, limits), mail polling and classification, message checks, firm sets, each board, each channel, the IIT Kharagpur college plug-in, profile lookups, `setup` and `check`.
- **Prior art.** The old pipeline's per-script self-tests (store, mail rules, the inbox evaluations, message check, SMTP send, campus sync, boards, forms, LinkedIn send, logging, firm sets). Their cases are ported as behaviour tests against fake samples, and the real samples they used are not carried over.
- **Not tested in v1.** The browser JavaScript snippets stay untested, the same as today.

## Out of Scope

- Any college other than IIT Kharagpur. The plug-in point exists, and IIT Bombay and others come from contributors.
- Tested Windows support. Binaries are built, but only macOS and Linux are tested.
- Any background process, daemon or scheduler.
- Sending anything without the user's review.
- A web app, hosted service or GUI.
- Tests for the browser JavaScript snippets.
- Rewriting the skills' logic. They are ported, not redesigned.
- Moving the author's own data in. That happens after v1, outside this repository.

## Further Notes

- **Done means:**
  - A fresh clone in a random folder passes `bpe setup` and `bpe check` in CI on macOS and Linux.
  - All fake-sample tests pass.
  - A scan finds no personal data anywhere in the repository or its history.
  - `/plan-day` runs with the example profile without errors.
- **After v1 (not tracked here):**
  1. The author makes a private copy, imports their old database with a one-off script that is never committed, and keeps their profile in a private repository.
  2. The old private pipeline repository and its stale share script are deleted.
- **Similar tools:** Tsenta and Sorce (YC) and ApplyPilot (open source) automate applying. This project differs in four ways: it covers campus portals, referrals and cold outreach; it puts a human review before every send; it runs inside Claude Code; and anyone can fork and extend it.
- **Port source:** port only from the `.claude/skills/` folder of the author's private `apply` repository, the live copy. The older `timetable` copy is frozen and stale (it still has the dropped launchd sensor and lacks `erp.js`), so never port from it.
- **Ticket order:** build in thin vertical slices, riskiest first. The first slice is the `bpe` entry point, the store and one fake-sample test, wired into CI.
