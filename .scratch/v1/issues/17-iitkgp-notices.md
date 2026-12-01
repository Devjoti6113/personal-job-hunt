# 17: IIT Kharagpur notices: shortlists, events and tasks

**What to build:** New placement notices are read for the student. A shortlist updates the right application. A test or pre-placement talk (PPT) date lands in `bpe where`. A registration form becomes a task with the right CV. Anything else is listed to read. The student no longer checks the notice board by hand.

Port from: the notice routing in the old `cdc_sync.py` `sync()`, and the notices part of `erp.js`.

**Blocked by:** 16 (IIT Kharagpur plug-in and sync)

**Status:** ready-for-agent

- [ ] The sync takes only new notices: type PLACEMENT, category not PPO, id greater than the last seen id.
- [ ] A notice for a firm known only from notices, carrying a form or registration link, a branch or all-departments match and a future date, becomes a task with a picked CV.
- [ ] For live or applied firms:
  - Shortlist: the profile's roll number or name is matched against the body and the attachment (PDF via `pdftotext`, or xlsx sheet XML). An attachment with no roll-number-like pattern prints "unreadable, check by hand". With one application it is set to `progress:shortlisted <d Mon>` or `closed:not shortlisted`. With several it asks "which role?".
  - A schedule or PPT with a date becomes a TEST or PPT event, with the venue parsed (or a default from the college config).
  - A CV submission or extension becomes a DEADLINE event on the earliest date, plus a form task if there is a link.
  - An urgent ask becomes a task. An urgent test becomes a TEST event.
  - Anything else prints `read: notice …`.
- [ ] Tasks are de-duplicated by link. A re-post of a done task prints "already done (re-posted)". A re-post of an open task moves its due date.
- [ ] Past TEST events get the outcome `taken`, or `missed` if the notice says so. `bpe oncampus outcome <event id> <text>` sets it by hand.
- [ ] Only notices for applied firms have their attachments downloaded.
- [ ] Fake-sample tests (made-up roll numbers and names) cover each routing branch, the unreadable attachment, the multi-application question, task re-posts, and outcomes.

## Comments
