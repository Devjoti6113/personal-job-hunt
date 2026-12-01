# 23: Done gate: fresh-clone CI and history scan

**What to build:** Proof that v1 meets the spec's definition of done. A fresh clone in a random folder sets up and checks clean on macOS and Linux. No personal data is anywhere in the repository or its history, including commit author emails.

**Blocked by:** 03 (Guard checks), 20 (Port the skills), 21 (Release binaries)

**Status:** ready-for-agent

- [ ] A CI job (macOS and Linux) clones the repository into a randomly named temporary folder and copies the example profile into `profile/`. It runs `bpe setup` and `bpe check`, and both pass.
- [ ] `bpe check --history` runs the personal-data and home-path checks over every commit's content in the full history. It also fails on any author or committer email that isn't a GitHub noreply address or an allowlisted fake domain.
- [ ] CI runs `bpe check --history` on every pull request.
- [ ] All fake-sample tests pass on both OSes.
- [ ] The repository passes `bpe check --history` today. If it doesn't, stop and tell the maintainer, because history is never rewritten without their say.
- [ ] The manual `/plan-day` run from 20 is linked from this ticket's comments.

## Comments
