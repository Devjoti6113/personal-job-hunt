# 10: People, status updates and follow-ups

**What to build:** The student tracks the people they contact (referrers, hiring managers, agency consultants) next to their applications. They update any row's status. Each day they get what is due: follow-ups, nudges, and jobs now ready to apply to. They also get a short "where am I" view of today's events and open tasks.

Port from: the old `add people`, `set`, `seen`, `due`, `where`, `stats` and `score` commands, and the due rules in `log.py`.

**Blocked by:** 09 (Mail actions), because `where` shows events created from mail.

**Status:** ready-for-agent

- [ ] A `people` table has firm, name, title, city, url, cv, kind, status, note, remarks, last_touch and next_due. It is unique on firm (case-insensitive) plus url, ignoring a trailing slash. Remarks carry `job=`, `fu=`, `fu2=` and `dm=` keys.
- [ ] `bpe add people <firm> <person> <city> <url> <cv> <status> [remarks]`. A person given as `Name (title)` is split into name and title. Duplicates print `already logged`.
- [ ] `bpe set applications|people <firm> <status> [remarks] [--role R] [--url U]`. The firm matches exactly, case-insensitive. The role is a substring match. Two or more rows with no single open one gives `ambiguous: <roles>`, and no match gives `no row for X`. Remarks are appended with `; `.
- [ ] `bpe seen <q>` does a substring search over applications and people, or prints `new`.
- [ ] `bpe due` lists:
  - a follow-up at opener +3 days, a second at +4 more, and close at +4 after that;
  - an invite doesn't start the clock until a DM is sent;
  - allies nudged after 3+ days (agency allies after 7+);
  - "ready to apply": a job url not yet applied to, with status `progress:referred` or `progress:told to apply`.
- [ ] `bpe where` lists events from now −2 h to +3 days (excluding PPT), open tasks, and the last campus sync time.
- [ ] `bpe stats [days=14]` and `bpe score` match the old output shape.
- [ ] Tests use the fake clock and cover: each due rule, ambiguous and `--role` set, the name/title split, trailing-slash dedupe, and the `where` window edges.

## Comments
