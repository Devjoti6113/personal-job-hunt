---
name: apply-offcampus
description: Decide whether one off-campus role fits, pick the CV, and prepare the application form for the student's approval. Use for each new job from `bpe jobs`, or when the student pastes a job link.
---

# Apply to one off-campus role

Input: a job id from `./bpe jobs` (or a URL the student gave).

## 1. Gate
- `./bpe firm "<firm>"`. Stop on `closed`. On `special`, follow only the
  route it names.
- If the student pasted a link, log nothing yet; treat it like a job.

## 2. Read the JD
Open the job URL (WebFetch; a browser if it needs JavaScript). Note:
role level, required stack, years of experience, location, deadline.

Skip (and `./bpe jobs skip <id>`) when any is true, saying why in one
line:
- needs 2+ years of experience, or is senior/lead/manager level;
- the student knows less than about a third of the required stack (check
  against the CV texts);
- not a software, ML, data or quant role;
- location outside India and not open to remote from India.

## 3. Pick the CV
Read `profile/cv/*.txt`. Choose by the JD's centre of gravity:
- `CV_SDE`: software engineering, backend, full stack, systems, C++.
- `CV_ML`: ML, AI, data science, NLP, speech, research engineer.
- `CV_Quant`: quant research, trading, risk, strats, quant dev.
Say which and why in one line.

## 4. Prepare the form
- `./bpe jobs queue <id>`.
- Collect answers: `./bpe answer-map "<label>" ...` for the form's
  labels; `./bpe get <field>` for personal fields.
- Free-text questions: reuse a story from `profile/stories.md`, adapted
  to the question; only CV facts. Keep it plain: no flattery.
- Anything `FILL-ME` or unanswered: collect these questions and ask the
  student once, together. Save each new answer with
  `./bpe answer add "<question>" "<answer>"`.
- Fill the form in the browser, attach the CV PDF, and stop before the
  submit button. Show the student: firm, role, CV, and every answer typed.

## 5. After the student's yes
Submit, then `./bpe jobs applied <id> <CV>`. If the site errors, leave the
job queued and report it.

Then hand the firm to `apply-referral` the same day: a referral on top of
an application is the playbook's main lever.
