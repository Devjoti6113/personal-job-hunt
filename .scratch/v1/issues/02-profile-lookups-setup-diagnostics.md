# 02: Profile, lookups and setup diagnostics

**What to build:** A student fills in one small details file plus a few plain files in `profile/`, guided by a committed example profile. The agent asks `bpe` for one field or one saved answer at a time instead of reading whole files. `bpe setup` prepares the profile (it extracts CV text), and `bpe check` tells the student in plain words what is missing.

Port from: the `apply` repo's `answer` and `answer-map` commands and `save_answer`, plus the hand-kept `cv.md`, `answers.md` and `stories.md` shapes. The answers move from the database to a plain file, as the spec says.

**Blocked by:** 01 (Tracer)

**Status:** done

- [x] A committed example profile shows the shape of every file a student fills in:
  - a TOML details file: name, emails and the role of each mail account (off-campus sending and forms, campus forms, placement mail), phone, links, date of birth, CGPA, degree, roll number, college, city and time zone;
  - an answers file;
  - a stories file;
  - a lessons file;
  - a firm lists file;
  - CV variants that the student names, as PDFs;
  - a secrets env example.
  It uses only made-up people at example domains.
- [x] `bpe get <field>` prints one field from the details file. An unknown or empty field is an `error:` line.
- [x] `bpe answer <topic>` prints the single best saved answer, or `error: no answer for <topic>`.
- [x] `bpe answer add <question> <answer>` adds the answer to the answers file. It collapses newlines and replaces an existing answer to the same question. The file stays readable and editable by hand.
- [x] `bpe answer-map <label>...` prints JSON `{label: answer|null}`. Matching is word overlap after removing stopwords, needs at least 0.5 coverage, and breaks ties by the closest wording.
- [x] Secrets (mail app passwords) are read only from a gitignored env file in `profile/`, never from the details file.
- [x] `bpe setup` extracts each CV PDF's text with `pdftotext` and saves it beside the PDF. If `pdftotext` is missing, it says so in one plain line and says how to install it.
- [ ] `bpe check` also checks the student's setup. It prints one plain line per missing file, missing required field, CV without extracted text, missing secret or missing `pdftotext`. It passes on a copy of the example profile.
- [x] Tests go through the entry point with a fake profile and cover: get, answer, answer add (including replacing an existing answer), answer-map coverage and tie-break, and each check diagnostic.

## Comments

**Built (agent, 2026-12-01).** `bpe get`, `answer`, `answer add`, `answer-map`, `setup` and the setup half of `bpe check`, all in `cmd/bpe/profile.go`, tested through `run` with a fake world (a fake `pdftotext` script) against a copy of `example-profile/`. CI installs poppler, copies the example profile, runs `bpe setup`, then `bpe check`.

**Criterion left unticked: "It passes on a copy of the example profile."** A plain copy fails `check` with `cv/X.pdf has no extracted text; run bpe setup` until `bpe setup` runs; after setup it passes (test and CI both do this). Shipping the extracted `.txt` would make a plain copy pass, but then a student who drops in their own PDF passes `check` with Asha Rao's text, so the text is generated, as spec.md's SETUP order ("run `bpe setup` and `bpe check`") has it. Suggest rewording to "passes on a copy of the example profile after `bpe setup`".

**Differences from the port (`apply`'s db.py), following this ticket and the spec:**
- `answer` prints one `- question: answer` line, the shortest matching question; the port printed every substring match. The whole line is kept so the agent sees which question matched.
- Answers live in `profile/answers.md` (one `- Q: A` line each), not the database. `answer add` collapses newlines, replaces case-insensitively in place, refuses a question containing ": " or an empty question/answer, and writes through a temp file, keeping the file's mode and any symlink.
- Mail passwords come from `profile/secrets.env` (`MAIL_PASSWORD_OFFCAMPUS`, `MAIL_PASSWORD_CAMPUS`, `MAIL_PASSWORD_PLACEMENT`), not the macOS keychain.
- `answer-map` keeps the port's stopwords, question-side coverage >= 0.5 and smallest-symmetric-difference tie-break, and does not escape HTML in the JSON.

**Decisions.** details.toml is read by a hand-written TOML subset (strings, bare values, sections, comments, BOM) because the spec allows only the stdlib and sqlite. `pdftotext` is a world field so tests fake it. `check` also flags CV text older than its PDF; setup dates the text as its PDF and deletes it when extraction fails. CVs are `*.pdf` in any case, symlinks followed, dotfiles (macOS `._`) skipped. Unreadable files are reported apart from missing ones.

**Review findings skipped:**
- answer-map can match on one shared word of a two-word question ("Current CTC" gets the Expected CTC answer). The ticket fixes the rule as question-side coverage >= 0.5; tightening it is a product call.
- A trailing `# note` after a secrets.env value stays in the value; nothing reads values until ticket 05.
- `example-profile/secrets.env` is committed with placeholder values only; it is the "secrets env example" the ticket asks for, and `profile/` is gitignored.
- One commit body line is 73 characters; fixing it would rewrite history.
- No diagnostic for malformed answers.md lines, CRLF handling or Windows: not asked for. Backups are ticket 04, firm matching ticket 06.
- Cosmetic: the "copy it from example-profile/" advice and error wording vary slightly between messages; profile.go is not split yet.
