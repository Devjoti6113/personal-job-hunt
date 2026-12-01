# Off-campus playbook

The rules the agent follows for off-campus applications, referrals and
cold outreach. Drawn from the off-campus, resume and LinkedIn guides I
follow, minus anything that is untrue or gets around a firm's own checks.
Read this before any off-campus run, together with `profile/lessons.md`.

## Where to look for roles
- **First choice:** funded startups and mid-sized firms paying 5–15 LPA.
  They get fewer applicants and answer faster than big product companies.
- **Sources, in order:** Wellfound (filter by role, location or remote,
  stipend and skills), YC's Work at a Startup, recently funded startups
  from funding news, LinkedIn Jobs (filter by experience level and date
  posted, newest first), Instahyre, Naukri, Indeed, Internshala, Hasjob.
- **Big product companies:** apply too, but expect about 1 interview per
  30 applications or referrals. These firms run hard DSA online tests, so
  only apply to them once the DSA plan is done.
- **Remote roles:** include remote-first startups, including US ones.
- **Fit check:** before you apply, read the JD. Skip the role if I know
  less than about a third of its tech stack. Pick the CV variant that
  matches the stack: software, quant, or a separate one for ML roles.

## How to apply to one role
1. Check the firm lists (`bpe firm`) and the tracker. Never apply twice to
   the same role.
2. **Find the person who posted the job.** Search their name plus the firm
   on LinkedIn and send them a short, personal connection note.
3. **Apply through the firm's own form.** Put the links into the form
   itself: CV, GitHub, LeetCode or other coding profile.
4. **If there's a take-home, do it properly.** Even when it doesn't lead
   to an offer, it becomes a project.
5. **Log it** with `bpe add applications` straight away.

## Referrals
- **Ask several people per firm, aiming for about 10.** Most won't reply.
- **For an open role:** a direct, short ask is fine. Include who I am, why
  this role, the job ID and link, and the CV that fits it.
- **For long-term contacts:** ask for guidance first and keep the
  conversation going. Only ask for a referral after that.
- **First-message shape:** name, college, one line on DSA (real numbers
  only), one real project with its stack and GitHub link, and a specific
  question about roles at their firm.
- **Follow up once,** about a week later. Then stop.

## Cold email and DMs
- Keep it plain and short: no flattery, no "esteemed organization", no
  life story. `bpe msg check` blocks these phrases.
- Name one real project and one real result. Ask for a specific next step.
- Quality over quantity: no mindless Easy Apply sprays. Stay within the
  daily send caps, which keep accounts from being flagged.

## What the CV and messages may claim
- **Only what is true and on my CV.** The real experience goes first: my
  actual internship. Never list a placeholder or invented internship.
- **CGPA:** show it on off-campus CVs when it's 8.1 or above.
- **Achievements:** only coding and technical ones, such as problems
  solved, ratings and ranks. Use percentiles where they read better than
  raw ranks, but they must be real.
- **Projects:** 4–6, the strongest first. Prepare a one-page summary of
  each, plus likely interview questions on its stack.
- **One email and one phone everywhere,** and one application per role.
  Don't use duplicate CVs with different contact details: firms treat
  that as gaming their system, and it breaks the tracker's duplicate check.
- **ATS-score websites don't matter.** Ignore them.

## LinkedIn profile, kept true
- **Name** in normal title case.
- **Headline:** real current or past role | real DSA numbers | real stack
  | degree and year. Use single `|` separators.
- **Featured section, in this order:** CV, LeetCode, GitHub, HackerRank,
  GFG.
- **Skills:** list both DSA and the dev stack.
- **Posts:** post regularly about real milestones, such as problems
  solved, contest ranks or a shipped project.
- **Connections:** send personalised requests to engineers and recruiters
  at target firms.

## Before an interview
- **Research the firm and role.** Read as many interview experiences for
  the same role as I can find (aim for 50) and prepare for what comes up
  most.
- **Revise my own projects' stacks** and the CS fundamentals.
- **Expect surprise rounds,** such as system design even for freshers.
- **Explaining a project:**
  - **Order:** what it does and who uses it, its modules, its main
    features (with a diagram), the stack, my own part, the hardest
    problem and how I solved it, and what I'd improve.
  - **Use STAR:** situation, task, action, result.
- **Prepare the cross-questions:**
  - why this technology and not another;
  - the database schema and normalisation;
  - how the frontend talks to the backend;
  - how it would scale (vertical vs horizontal);
  - what happens if the database fails;
  - how to make queries faster.
- **For a take-home:** be ready to explain how I'd do it without any
  external library I used. Include class, sequence and use-case diagrams.

## Mindset
- **It's a numbers game.** Roughly 1 reply per 10 applications or
  referrals is normal. Keep applying daily for months, not days.
- **Keep upskilling alongside.** Before applying anywhere, finish at least
  the beginner DSA plan plus hashing, two pointers, sliding window and
  binary search. Keep building dev projects too.
