# 04: Profile git backups

**What to build:** A student who keeps `profile/` as its own private git repository gets their data backed up with history automatically. After every `bpe` verb that writes, the change is committed and pushed. A student who doesn't use git notices nothing.

Port from: the old `commit.sh` and `export_commit`. There is no markdown export any more: the database and the plain files are the only copies.

**Blocked by:** 01 (Tracer)

**Status:** done

- [x] When `profile/` is a git repository, every `bpe` verb that writes commits the files it changed in `profile/`, and only those.
- [x] The commit subject says what happened (for example `Log application: <firm>`). It is cut to 50 characters and never carries AI attribution.
- [x] If the profile repository has a remote, `bpe` pushes. A failed push prints one warning line, but the write still succeeds.
- [x] When `profile/` is not a git repository, nothing is committed and nothing is printed about git.
- [x] Tests run against a temporary git repository in the fake world. They cover: a write makes exactly one commit containing only the changed files; a long subject is cut to 50 characters; no repository means no commit and no error.

## Comments

**Built.** `backup` in `cmd/bpe/main.go` runs after each write that succeeded. The three writing verbs call it: `add applications` (`bpe.db`), `answer add` (`answers.md`) and `setup` (the `cv/*.txt` it wrote or removed). It does nothing unless `profile/.git` exists. Otherwise it stages only those files, commits only the paths that changed, and pushes when the repo has a remote. A remote with no upstream yet gets one through `push.autoSetupRemote`. Any git failure adds one `warning:` line, and the write and exit code 0 stand.

**Differences from the port** (`commit.sh`, `export_commit`); the ticket wins:
- A subject over 50 characters is cut, not refused. It is collapsed to one line first, so a multi-line answer can't add a body.
- AI attribution is kept out by construction: each subject is a fixed prefix plus the firm or question. The port's regex refusal was not ported.
- A failed push prints one warning line. The port either ignored it or exited.
- The markdown export is gone, as the ticket says.

**Hardening from review.** Each item protects "only those files", "nothing printed without a repo" or "the write still succeeds":
- Inherited `GIT_DIR`-style and `git -c` variables are stripped.
- `GIT_CEILING_DIRECTORIES` stops a broken `profile/.git` from reaching a parent repo.
- `:(literal)` pathspecs are used, so `CV[1].pdf` matches only itself.
- Linked files are committed at their target. A file linked outside `profile/` is left out.
- After a failed add or commit, the paths are reset to HEAD.
- A rejected push's warning says why.

**Decisions:**
- After a failed extraction, `setup` commits the removal of the old text. The text was stale, so the removal is part of the write.
- A file the student gitignores (say `bpe.db`) blocks that backup with a warning on every write, instead of committing the rest quietly. Skipping it would hide that the student's data isn't backed up.

**Review findings skipped:**
- No timeout on ssh or gpg prompts during commit or push. `GIT_TERMINAL_PROMPT=0` covers HTTPS only, and the write has already landed by then. The ticket asks for no timeout knob. The ceiling is marked `ponytail:` in `backup`.
- `why` is not shared with `guard.go`, because guard prints git's full stderr.
- The rest were judgement calls not worth the churn: splitting `backup` up, a `warn` helper, a named env-var list, and test-setup helpers for hooks or the 9-argument `add applications` call.
