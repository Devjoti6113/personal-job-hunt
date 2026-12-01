# 20: Port the skills

**What to build:** Opening Claude Code in the project folder loads the pipeline's skills as project skills. `/plan-day` runs the student's day across every route, calling `bpe` verbs only. Each skill's logic and wording stays as it is today.

Port from: `plan-day`, `apply-answer`, `apply-form`, `apply-headhunters`, `apply-inbox`, `apply-offcampus`, `apply-outreach`, `apply-referral` and the `apply-shared` reference docs, in the `apply` repo's `.claude/skills/` (never the stale `timetable` copy). `apply-cdc` was already moved in 16.

**Blocked by:** 03 (Guard checks), 04 (Backups), 09 (Mail actions), 10 (People), 12 (Boards), 13 (LinkedIn), 14 (Forms), 15 (Lessons), 18 (On-campus apply), 19 (Cover letters and review page)

**Status:** ready-for-agent

- [ ] Only three kinds of change are made:
  - every script call becomes the matching `bpe` verb;
  - every personal detail becomes a `bpe get` or `bpe answer` lookup;
  - every path becomes relative to the project folder.
  A diff against the source shows nothing else, apart from the drops below.
- [ ] Every `export` plus `commit.sh` step is removed, because `bpe` backs up after each write.
- [ ] Every macOS keychain step is replaced by the secrets file. The clipboard step in `apply-answer` names the OS's own tool (`pbcopy` on macOS, `wl-copy`/`xclip` on Linux).
- [ ] The `plan-day` portal keep-alive check moves into the IIT Kharagpur `/oncampus` skill, with no absolute path.
- [ ] No skill contains the author's personal data. Any example in a skill uses the example profile's made-up person.
- [ ] `bpe check` passes, including the home-path and personal-data checks over the skills.
- [ ] Manual run: with a copy of the example profile, `/plan-day` reaches "Caught up as of HH:MM" or "Not caught up: <source>, <why>" for every source without an error. The result is recorded in this ticket's comments.

## Comments
