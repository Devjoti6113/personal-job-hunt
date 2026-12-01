# 19: Cover letters, review page and contact checks

**What to build:** A student gets a one-page cover letter PDF with their own header. They can open the day's review queue as a readable page in any browser. Review add also catches the two outreach mistakes the old review page caught: contacting someone twice, and asking for a referral with no job link.

Port from: the old `cover_letter.py` and `review.py`. Drop `review.py`'s macOS-only auto-open.

**Blocked by:** 02 (Profile), 08 (Review queue), 10 (People)

**Status:** ready-for-agent

- [ ] `bpe cover <Company> [out.pdf] < body` refuses a body over 300 words. Otherwise it renders an A4 PDF with headless Chrome, with a header built from the profile (name, email, phone, city, LinkedIn, GitHub). It saves the PDF and the text in `profile/` under the company name.
- [ ] Chrome is found on PATH or in the standard install location for macOS and Linux, with no absolute home path in the code. `bpe check` reports missing Chrome as one plain line.
- [ ] `bpe review page [date]` writes an HTML page of that day's reviews (pending first, draft vs final where they differ) into `profile/` and prints its path. It never opens the page itself.
- [ ] `bpe review add` also refuses: a person already contacted on that channel (`already contacted: <who>`), and a referral ask with no job link (`referral with no job link`).
- [ ] Tests cover: the 300-word refusal, the header fields from the profile (with Chrome replaced by a fake renderer in the world), the review page contents, and both new refusals.

## Comments
