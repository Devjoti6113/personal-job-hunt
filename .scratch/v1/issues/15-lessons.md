# 15: Lessons

**What to build:** When the student asks the agent to reflect, it records what helped and what misled in a plain lessons file. The file has hard limits, so it stays short and evidence-backed. The skills read only the active lessons for their own scope.

Port from: the old `lessons` and `lesson` commands. Lessons move from the database to the plain lessons file in `profile/`, as the spec says.

**Blocked by:** 02 (Profile)

**Status:** ready-for-agent

- [ ] The lessons file has `## Active` and `## Promoted` sections. Each lesson has an id `L<n>`, scope, helped and misled counts, added date, rule and evidence. It stays editable by hand.
- [ ] `bpe lessons [scope...]` lists active lessons for the given scopes plus `all`.
- [ ] `bpe lesson add <scope> <rule> <evidence>` requires evidence and allows at most 3 a day.
- [ ] `bpe lesson helped|misled|promote <id>...`. Promote moves the lesson to `## Promoted`.
- [ ] `bpe lesson merge <keep> <dup>` sums the counts, joins the evidence and removes the duplicate.
- [ ] Tests use the fake clock and cover: the daily limit, missing evidence, promote, merge, and scope filtering.

## Comments
