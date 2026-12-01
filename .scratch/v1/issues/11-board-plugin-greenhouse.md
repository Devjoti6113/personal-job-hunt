# 11: Board plug-in point and Greenhouse

**What to build:** A student asks `bpe` for a firm's open roles and sees them listed, without opening the careers page. A role found counts as a hiring signal for that firm. Boards are plug-ins, with the same shape as channels (one folder, one registration line, one fake-sample test), and Greenhouse is the first.

Port from: the Greenhouse part of the old `boards.py`.

**Blocked by:** 06 (Firm sets), 08 (Review queue, which creates the plug-in registration and its check)

**Status:** ready-for-agent

- [ ] `bpe board <firm> <slug>` queries every registered board for the slug. Greenhouse uses `boards-api.greenhouse.io/v1/boards/{slug}/jobs`.
- [ ] Requests use User-Agent `curl/8` and a 15 s timeout. A 404 is silent, and other errors go to stderr without stopping the other boards.
- [ ] It prints `board | title | location | url` per role, or `no open roles`. No filtering.
- [ ] Any role found sets the firm's hiring-signal date to today, saves its ATS slug, and prints `hiring signal: <firm>`.
- [ ] It never creates an application and never changes firm state.
- [ ] The board registration file lists Greenhouse, and the plug-in-has-test check covers boards.
- [ ] Tests serve a fake Greenhouse response from the fake network and cover: roles listed, no roles meaning no signal, a 404 printing nothing, and firm state unchanged.

## Comments

**2026-12-01, from ticket 06:** The `firms` table (domain, ATS slug, hiring signal date) doesn't exist yet; ticket 06 needed none of its fields. Create it in store/schema.sql here, the first ticket that writes them.
