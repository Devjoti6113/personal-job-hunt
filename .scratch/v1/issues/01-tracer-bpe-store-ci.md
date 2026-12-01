# 01: Tracer: `bpe` entry point, store and CI

**What to build:** The thinnest working path through the whole system. A student runs `bpe add applications …` from the project folder. The application is recorded in a SQLite database inside `profile/`, and a second apply to the same role is refused. A contributor runs `bpe check` and CI runs the same thing on every pull request on macOS and Linux. Everything later hangs off this skeleton.

Port from: the `apply` repo's store module (`db.py`, `schema.sql`) for the `add applications` command, its dedupe rule and its status vocabulary only. Other tables arrive with the tickets that need them.

**Blocked by:** None (can start immediately)

**Status:** done

- [x] `bpe` builds with plain `go build`, using only the standard library and `modernc.org/sqlite`.
- [x] One entry point takes the arguments, an output stream and a world (network, mailbox, clock, profile folder). The real binary passes the real world, and tests pass a fake one.
- [x] The profile folder is `profile/` under the project folder. Nothing assumes a home-directory location.
- [x] The database is created inside the profile folder on first use. The `applications` table has firm, role, city, channel (campus or off), cv, status, note, url, remarks and applied_at. It is unique on firm (case-insensitive) plus url.
- [x] `bpe add applications <firm> <role> <city> <url> <cv> <status> [remarks]` prints `added: <row>`. A repeat with the same firm (any case) and url prints `already logged: <firm> <url>` and writes nothing.
- [x] Status must be one of `submitted`, `progress:<note>`, `offer`, `needs-you`, `skipped` or `closed:<note>`. Anything else is an `error:` line.
- [x] Any output starting with `error` exits with code 1.
- [x] `bpe check` runs gofmt (it fails on unformatted files), `go vet` and all tests. It prints each failure plainly and exits non-zero on any of them.
- [x] A GitHub Actions workflow runs `bpe check` on every pull request and on pushes to main, on macOS and Linux.
- [x] A test calls the entry point with a fake world and a fake profile. It asserts that "a second apply to the same role is refused", both on the printed output and on the database row count.
- [x] `profile/` and `days/` are gitignored.

## Comments

Built `cmd/bpe`: one `run(args, out, world)` entry point, `add applications` and `check`, plus the `check` workflow on ubuntu and macOS. Decisions:

- `go build ./cmd/bpe` gives the `bpe` binary. The module path is the GitHub repo, so main lives in `cmd/bpe`, not the repo root.
- The world holds only the profile folder and the clock for now. The network and the mailbox join it with the tickets that first use them, so no interface is guessed before its first caller.
- `add applications` always logs channel `off`, as the apply store did. The database is `profile/bpe.db`.
- The status vocabulary and the dedupe rule are CHECK and UNIQUE in `schema.sql`, as in the apply store. `progress` and `closed` require a note after `:`, and the other statuses refuse one. This is stricter than the apply store, which let any status carry a note, and it matches the vocabulary above.
- A missing `profile/` folder is a plain error that says to run from the project folder. bpe does not create the folder, so running it from the wrong place leaves no stray `profile/` behind.
- `check` runs in the project folder, which is the parent of `profile/`.
