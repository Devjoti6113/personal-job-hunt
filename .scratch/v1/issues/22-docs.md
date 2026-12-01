# 22: Docs

**What to build:** A student goes from "Use this template" to a working `/plan-day` in one sitting, using only the docs. A student at another college or with different targets knows what to change. A contributor knows exactly where new code goes.

**Blocked by:** 20 (Port the skills)

**Status:** ready-for-agent

- [ ] README covers what it is, who it's for, and the supported platforms (macOS and Linux tested; Windows binaries built but untested). It includes a plain-words warning that automating LinkedIn breaks LinkedIn's terms and can get an account restricted, and a link to SETUP.
- [ ] SETUP walks through, in order:
  1. make a private copy from the template;
  2. download `bpe` (or build it);
  3. install `pdftotext` (and Chrome for cover letters);
  4. fill in the profile: details, CV variants, answers, stories, firm lists, mail rules and date of birth;
  5. add secrets;
  6. run `bpe setup` and `bpe check`;
  7. run `/plan-day`.
  It includes a light, funny note about keeping the copy private, and the optional private git repository for `profile/`.
- [ ] Customization covers editing the skills' wording and rules, firm lists, mail rules, CV variants and their keywords, send limits, and adapting a college by copying the IIT Kharagpur folder.
- [ ] CONTRIBUTING has three recipes (add a college, add a board, add a channel). Each is one folder, one registration line and one fake-sample test. It explains the pull-request flow: CI must pass and the maintainer reviews. It states the rule that a correction given to the agent twice becomes a check.
- [ ] LICENSE is MIT (already present).
- [ ] Every command in the docs is run once on a fresh copy and works. The docs pass `bpe check`.

## Comments
