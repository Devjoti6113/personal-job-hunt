# 12: Lever, Ashby and the careers-page probe

**What to build:** The other boards firms actually use, plus a careers-page probe for firms with no ATS. The probe finds the contact addresses a firm publishes on its own site and any job links there. It never guesses an address pattern.

Port from: the Lever and Ashby parts of the old `boards.py`, and `find_emails.sh`. The old `probe_ats.sh` duplicates `boards.py`, so don't port it.

**Blocked by:** 11 (Board plug-in point)

**Status:** ready-for-agent

- [ ] Lever is a board plug-in: `api.lever.co/v0/postings/{slug}?mode=json`, plus the EU host.
- [ ] Ashby is a board plug-in: `api.ashbyhq.com/posting-api/job-board/{slug}`. It needs the `curl/8` User-Agent, because Ashby refuses the default with 403.
- [ ] `bpe probe <slug> <domain> [github-org]` fetches the home, careers, career, contact, contact-us, about, about-us, team, jobs, privacy and privacy-policy pages in parallel, with a 10 s timeout and a browser User-Agent.
  - It prints `address\tsite:/<page>` per address found. Image names, example/`you@`/`name@` addresses and site-builder domains are filtered out.
  - It prints ATS and form links as `jobs:/<page>`.
  - Output is sorted and de-duplicated so the same source wins on every run. Pages that fail to fetch are reported on stderr.
- [ ] With a GitHub org, it adds commit-author addresses at the firm's domain, from up to 15 non-fork repos, top 8, as `github commit (<name>)`.
- [ ] It ends with `MX: <record>`, using the standard library's DNS lookup.
- [ ] Each board has its own fake-sample test. Probe tests serve fake pages from the fake network and cover: filtering, stable ordering, a failed page, and job links.

## Comments
