# 07: Message checks

**What to build:** Before anything is queued for review, `bpe` checks the draft. It blocks flattery, filler, placeholders, claims that aren't on the chosen CV, over-long messages, and messages to firms the student must not contact on that channel. The output names each problem so the agent can fix the draft.

Port from: the old `msg_check.py` and the BANNED list in `review.py`. Do not port their sample good draft, which contains the author's facts: write a fake one.

**Blocked by:** 02 (Profile), 06 (Firm sets)

**Status:** done

- [x] `bpe msg check <channel> <firm|-> <file> [CV]` prints one line per violation and exits 1, or prints `ok`.
- [x] Length: email at most 100 words (body only, the `Subject:` line excluded); dm and inmail at most 50 words; invite at most 200 chars. Output: `N words > M for <channel>` or `N chars > 200 for invite`.
- [x] Label lines such as `subject:`, `hook:` or `body:` are flagged as `label: X:`. Skipped for `form`, so JSON keys pass.
- [x] Flattery and filler: a case-insensitive phrase list (em dash, "hope you", "i'd love", "just checking in", "excited", admire, impressive, big/huge fan, amazing, incredible, "love what you", and the rest of the old list). Output: `flattery: "x"`.
- [ ] Placeholders: `<…>`, `[…]` or `{…}` up to 40 chars, and TODO, TBD, XXX, lorem. Output: `placeholder: x`.
- [ ] Claims: any number containing `.`, `,` or `%` must appear literally in the chosen CV variant's extracted text, or in any variant's text if no CV is given. Plain integers are not checked. Output: `claim not in <CV>: n`.
- [x] An email without a CV, or naming a CV variant with no PDF in the profile, is a violation.
- [ ] Firm gate (skipped for `-`): closed is always refused; campus is refused unless the channel is form or the college channel; protected is refused unless the channel is invite. Output: `firm <state>: <reason>`.
- [x] Tests cover every rule, including: "a message with a claim not on the CV is blocked", a college-channel message to a campus firm allowed, and a reply to a closed firm flagged.

## Comments

### 2026-12-01: done

Built `bpe msg check <channel> <firm|-> <file> [CV]` in `cmd/bpe/msg.go`.
It prints one line per problem, each problem once, and exits 1, or prints
`ok`. Every rule is tested through `run` with a fake world, fake CV
variants (`CV_Quant`, `CV_Data`) and a newly written fake draft. The old
GOOD draft was not ported.

Three criteria are left unticked. Each is met in spirit but narrowed by
a decision made in review:
- Placeholders. An `<…>` holding `@` or `://` is an address. A `[…]`
  followed by `(` is a Markdown link's text. A `[…]` holding only
  numbers is a JSON list. None of these is flagged, although the
  ticket flags every `<…>` and `[…]` up to 40 chars.
- Claims. A claim must equal one of the CV's own whole numbers, not
  just appear in the text. "2.4%" fails on a CV that says "12.4%", and
  "12.4" fails against "12.4%".
- Firm gate. `-` is allowed only on `reply`. Elsewhere it is an
  error, not a skip: a cold message always has a firm to gate.

Differences from the port source and other decisions:
- The college channel is `campus`, matching the store's channel. The
  old code used `cdc`.
- INMO was dropped from the flattery list. It was a fact about the
  author, not a phrase.
- With no CV named, the claim line reads `claim not in any CV: n`.
- These are errors: an unknown channel, an empty firm name, and an
  empty CV name. Each would silently skip a rule.
- "no CV file" applies on every channel. Claims are checked in the
  Subject line too.
- Flattery matches whole words, and spaces match across line breaks.
  The em dash matches anywhere. A curly apostrophe is normalised.
- Labels may follow a list number ("1. Hook:"). Only markup or a
  number may come before the colon, so "Ask me after 5:30" passes.
  Labels print without their markup.
- A Subject line is stripped for email and InMail, markup and all.
- An empty draft is flagged.
- A form's JSON keys are the firm's words. Only the answers are
  checked.
- A CV PDF without its `.txt` says to run `bpe setup`. With no CV
  named, it matters only when the draft has claims.

Review findings skipped:
- Dates and times count as claims, as the ticket asks. There is a
  ponytail note on `claim`.
- The CV name must be the exact file stem. Folding case or `.pdf` is a
  nit, also with a ponytail note.
- A reply to a protected or campus firm is refused, per the gate rule
  as written. Revisit if follow-ups after an accepted invite need it.
- `[Company](url)` is not flagged. A placeholder as link text is rare.
- Lowercase `todo` is not flagged, because "todo app" is prose.
- Judgement calls not taken:
  - splitting `msgCheck`;
  - longer variable names;
  - an `ok` constant;
  - a channel type. Its rules move beside the channel once channels
    become plug-ins (ticket 13 on).
