# 14: Form channel

**What to build:** Application forms are filled from saved answers in the student's browser tab after approval. The form refuses to fill if the wrong mail account is signed in. Every answer used is saved, so it is never typed twice. The student submits by hand after checking a screenshot.

Port from: the old `form.py`, `form.js` and `readback.js`.

**Blocked by:** 02 (Profile), 08 (Review queue)

**Status:** ready-for-agent

- [ ] The form channel is a registered channel plug-in with its own fake-sample test.
- [ ] `bpe form dump` prints JavaScript that returns `{account, fields[{label, type, options}]}` for the page.
- [ ] `bpe form fill <id>` needs an approved form review whose text is answers JSON.
  - The expected account is the campus-forms account if the firm state is campus, else the off-campus account (both from the profile).
  - Each answer is saved through `bpe answer add`.
  - It prints JavaScript that fills the form.
- [ ] The fill script aborts with `signed in as X; this form needs Y` if the wrong account shows. It fills text, radio, checkbox and select fields, and leaves listbox and file fields to the student. It returns `{ok, account, mismatches, byhand, readback}`.
- [ ] Tests cover (Go side only): the expected account for campus vs non-campus firms, answers saved, and refusal without an approved form review.

## Comments
