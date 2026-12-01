# personal-job-hunt

My off-campus job-hunt pipeline, built on
[begging-pipeline-for-employment](https://github.com/aaryan-pradhan/begging-pipeline-for-employment).
Open Claude Code in this folder and run `/plan-day`.

## What runs each day

`/plan-day` (in `.claude/skills/`) does, in order:

1. **Mail:** fetches and sorts new mail, and lists offers, interview or test
   mail, and replies first.
2. **New roles:** pulls open roles from about 35 firms' job boards
   (Greenhouse, Lever, Ashby) and keeps the ones that fit my roles and
   locations.
3. **Apply:** for each new role, reads the JD, skips poor fits, picks a CV
   (SDE, ML or Quant), fills the form, and stops for my yes before
   submitting.
4. **Referrals and cold emails:** finds people at the firm, drafts short,
   true messages, and queues them.
5. **Review:** I approve or drop each draft.
   - Approved emails go out with my CV attached.
   - LinkedIn messages I send by hand, because automating LinkedIn breaks
     its terms.
6. **Close:** a summary of the day, plus new lessons learnt.

The rules it follows are in [`playbook/offcampus.md`](playbook/offcampus.md).

**Safeguards:**
- Nothing is sent without my approval.
- No role is applied to twice.
- No claim goes out that isn't on my CV.
- Closed and special firms are left alone.
- Daily limits: 15 emails, 40 DMs, 20 invites and 20 new firms.

## Setup

Needs:
- Go 1.24+
- `pdftotext` from poppler: `winget install oschwartz10612.Poppler` on
  Windows, `brew install poppler` on macOS, `sudo apt install
  poppler-utils` on Linux.

```sh
go build -o bpe ./cmd/bpe        # bpe.exe on Windows: go build -o bpe.exe ./cmd/bpe
./bpe setup                      # extracts each CV's text
./bpe check                      # prints "ok" when everything is set
```

`profile/` holds my details, CVs, answers, stories, firm lists, the boards
to watch, and passwords. It is gitignored. Values marked `FILL-ME` are
still unknown, and the agent asks for them before using them.

To send email and read mail, make a Gmail app password and paste it into
`profile/secrets.env`: Google Account > Security > 2-Step Verification >
App passwords. Until then, everything else works and emails wait in the
queue.

## Commands

```sh
./bpe jobs fetch                       # new fitting roles from every board in profile/boards.md
./bpe jobs                             # new roles; also: queued, applied, skipped
./bpe jobs applied <id> <CV>           # log an application (duplicates refused)
./bpe jobs skip <id>...
./bpe board greenhouse:<slug>          # one firm's roles, unfiltered: check a slug before adding it
./bpe review add <channel> <firm> <who> <CV|-> <why> <file>   # queue a draft (checked first)
./bpe review                           # what's waiting for approval
./bpe review approve|drop <id>...
./bpe send <id> [--dry-run]            # send an approved email
./bpe review sent <id>                 # record a LinkedIn message sent by hand
./bpe caps                             # today's sends vs limits
./bpe mail poll                        # fetch and sort new mail
./bpe firm "<name>"                    # a firm's state in profile/firms.md
./bpe get <field> / ./bpe answer "<topic>"
```

Not built: LinkedIn sending (by hand on purpose), on-campus portal
automation, and sending email replies in the same thread.
