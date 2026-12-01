# personal-job-hunt

My copy of [begging-pipeline-for-employment](https://github.com/aaryan-pradhan/begging-pipeline-for-employment).

## Setup

Needs Go 1.24+ and `pdftotext` (`brew install poppler` on macOS, `sudo apt install poppler-utils` on Linux).

```sh
go build -o bpe ./cmd/bpe        # build the command
cp -r example-profile profile    # then fill in every file in profile/ with your own details
# put your CV PDFs in profile/cv/ and your Gmail app passwords in profile/secrets.env
./bpe setup                      # extracts CV text
./bpe check                      # should print "ok"
```

`profile/` is gitignored, so your personal details never get committed.

## Off-campus rules

[`playbook/offcampus.md`](playbook/offcampus.md) is how off-campus applications, referrals and cold outreach are done here. The agent reads it before every off-campus run.

## Commands that work today

```sh
./bpe get emails.offcampus                     # one field from details.toml
./bpe answer "notice period"                   # a saved answer
./bpe answer add "<question>" "<answer>"       # save an answer
./bpe firm "Acme Labs"                         # which firm list a firm is on
./bpe add applications <firm> <role> <city> <url> <cv> submitted   # log an application (duplicates are refused)
./bpe msg check ...                            # check a message before sending
./bpe mail poll                                # fetch and sort new mail
```

Status values for `add applications`: submitted, progress, offer, needs-you, skipped, closed.

Not built yet (see `.scratch/v1/issues/`): sending email, job boards, LinkedIn, forms, on-campus applying, and the Claude Code skills (`/plan-day` and the rest).
