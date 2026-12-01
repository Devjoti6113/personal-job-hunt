# 03: Guard checks: home paths, personal data, SQL boundary

**What to build:** `bpe check` stops a contributor from committing the three mistakes the author kept correcting by hand: absolute home paths, real personal contact data, and SQL scattered outside the store. Each failure names the file and line, so the fix is obvious.

Port from: the old `check_all.sh` (its AST guard that keeps SQL in the store, and its sample-address grep with an allowlist).

**Blocked by:** 01 (Tracer)

**Status:** done

- [x] `bpe check` fails on an absolute home path in any tracked file (for example a `/Users/<name>/` or `/home/<name>/` prefix, or a path built from the home directory). Output is `file:line: absolute home path`.
- [x] `bpe check` fails on an email address in any tracked file outside the example profile and outside an allowlist of fake domains (`example.com`, `example.org`, `example.net`, `.test`, `.invalid`). Output is `file:line: real email address`.
- [x] `bpe check` fails on a phone-number pattern outside the example profile. Output is `file:line: phone number`.
- [ ] Only the store package may import the SQL driver or run SQL. Any other package that does fails `bpe check` with `file:line: SQL outside the store`.
- [x] The allowlist lives in one place and is easy to extend.
- [x] A test runs the check against a small fake source tree that has one of each violation and one clean file. It asserts that every violation is reported and that the clean file isn't.
- [x] The repository itself passes all these checks.

## Comments

**Built (agent):** `bpe check` now runs the guards in `cmd/bpe/guard.go` before gofmt, go vet and the tests. They scan every file git lists, tracked or new, and skip ignored files, so `profile/` is never read. Each hit prints one line: `error: <file>:<line>: <problem>`. The SQL code moved into a new `store/` package (`store.AddApplication`, `store.ErrLogged`, `store/schema.sql`), so `cmd/bpe` no longer imports the driver. The fake domains are the `fakeDomains` list in `guard.go`, the one place to extend them. `example-profile/details.toml` now uses `example.org` in place of `example.edu`, which is not a reserved domain.

**Decisions and differences from the ticket and the port source:**
- Every line starts `error: `, so `run` exits 1 the way every other bpe failure does. The rest is `file:line: <problem>`, as the ticket asks.
- Criterion 4 is left unticked. `_test.go` files in any package may import the driver and run SQL, which the ticket's "any other package" wording forbids. The reason is that the spec wants tests to check what landed in the database, and the old `check_all.sh` likewise spared its selftest functions. To meet the rule as written, exempt tests only under `store/` once the store has a read function the tests can call.
- Port source: `check_all.sh` grepped only webmail domains (gmail, yahoo and so on) under `samples/`, with an allowlist of names. Following the ticket instead, any domain that isn't fake is flagged in every tracked file. Its Python AST guard is now a Go one. The guard flags imports of `database/sql` and `modernc.org/sqlite` (and their subpaths), plus `Exec`/`Query`/`QueryRow`/`Prepare` calls (and their `Context` forms) that take at least one argument, outside `store/` and its subfolders. ponytail: it matches by method name, so a non-SQL `Query(x)` would be flagged too; go/types is the upgrade.
- What counts as a home path: a `/Users/<name>` or `/home/<name>` prefix (not one inside a URL or a longer path), a Windows `C:\Users\<name>` in any case, a tilde path, the HOME variable read from the shell or from Go, Go's home-folder lookups, and Windows' user-profile variable. The exact list is the `homePath` regex in `guard.go`. A symlink is checked by its target path, because that path is what git commits.
- What is not an address: an scp remote (`git@host:path/`), an `ssh://` remote, and an image name such as `logo@2x.png`.
- Phone shapes: ten digits starting 6-9, run together or split 5 and 5 by a space, with an optional country code; 3-3-4 split by spaces, dashes or dots; or `+` and 11-13 digits. Digits inside a path, a URL or a decimal are skipped, and so are salary ranges such as `50000-80000`. ponytail: only these shapes; add one when a real number slips through.
- A folder without `.git` (for example a zip download) skips the guards. If git fails, check prints an error. A file that can't be read is reported. Binary files, found by git's NUL-byte test, are skipped.

**Review findings skipped:** `Phone:-<number>` glued to a dash after a label is not caught; that is the phone-shape ceiling above. Matching SQL by name, without go/types, is the ceiling noted above. Three review rounds ran, and every other finding was fixed test-first.
