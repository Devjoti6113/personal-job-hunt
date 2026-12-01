# Firm lists

Read by `bpe firm <name>` and every gate before acting on a firm. One firm
per line: `- Name: reason`. Case, punctuation and words like Pvt, Ltd,
India or Group don't matter, and a shorter name matches a longer one that
starts with it ("Acme" is "Acme Labs"). Two names that share a first word
of 5 or more letters are one firm too ("Globex Tokyo" is "Globex Markets"),
unless the word is a common one like General or Global. Add a firm the day
you decide on it.

## closed
Firms you are done with: never contact or apply.
- Example Capital: rejected twice off-campus (2026-01-05)

## B
Firms to reach off-campus first.
- Acme Labs: hires from the department every year

## special
Firms with their own route: only that route.
- Initech: referral only, no cold email

## aliases
Other names for one firm: `- Other name: Name`.
- ECap: Example Capital

## last year
Firms that came on campus last year, one role per line: `- Name: role`.
Until placement_day in details.toml they are connect-only, unless they
came only for hardware or core roles.
- Globex: Software Engineer
- Globex: Physical Design Engineer
