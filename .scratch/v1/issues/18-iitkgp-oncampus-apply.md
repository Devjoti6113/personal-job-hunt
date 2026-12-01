# 18: IIT Kharagpur on-campus apply

**What to build:** For every open portal role, the student gets a proposal: the right CV, the cut-off and the start of the job description. It goes in the review queue like any other send. After they approve, the portal script clicks "Apply with CVn" in their tab, and `bpe` records only applies the portal confirms.

Port from: `propose()`, `pick_cv` and `record_applies` in the old `cdc_sync.py`, and the apply mode of `erp.js`.

**Blocked by:** 08 (Review queue), 17 (Notices)

**Status:** ready-for-agent

- [ ] The college channel is a registered channel plug-in with its own fake-sample test. It is excluded from the new-firm limit.
- [ ] Propose: open grid rows sorted by deadline. A missing JD prints `no JD`. A row with no live review gets a college-channel review whose text is `Apply with CVn` and whose why is `<role key> · cut-off X · <first 300 chars of JD>`. Rows are never skipped for CGPA or branch.
- [ ] CV picking counts keyword hits per CV variant, using a keyword list per variant in the profile. A tie gives `CV?`.
- [ ] Apply mode: for each approved item, the portal script opens the role, checks the firm name, clicks "Apply with CVn", waits for "Successfully applied", reloads the grid and posts the result. (The script is not tested, per the spec.)
- [ ] Record: an approved review with no CV goes back to pending with "needs a CV". A role page without "Cancel apply" is a failure. Otherwise a campus application and a college-channel send with result "Successfully applied" are logged, and the profile backup runs.
- [ ] Fake-sample tests cover: deadline order, no JD, CV pick including a tie, the needs-a-CV bounce-back, a failed apply, and a successful apply logged once.

## Comments
