# Mail rules

How `bpe mail poll` sorts each mail into one class: sent, noise, ack,
bounce, linkedin, placecom, rejection, progress, offer or human-asks.
Edit the lists under each `## section`, one entry per `- ` line; other
lines are notes. Case never matters. Your own addresses come from
details.toml, and a firm you logged is never sorted as noise.

Three kinds of entry:

- **Phrases** match anywhere in the text.
- **Senders** match whole parts of the sender's address, between `@` and
  dots: `axis` matches statements@axis.bank.example, never praxis.example.
- **Patterns** are Go regular expressions (RE2: no lookarounds); a
  section's patterns match if any one does.

The rules run in this order, and the first that fits wins: own address,
bounce, LinkedIn, placement sender, job alert, noise sender or subject,
rejection, offer, a person's `Re:`, done subject, test subject, ack
subject, progress phrase, ack phrase, robot or newsletter, else
human-asks. The text a rule reads is the subject and the first 1000
characters of the body.

## bounce
Patterns, on the sender and the subject.
- mailer-daemon|postmaster|delivery status notification|undeliverable
- delivery has failed|address not found

## linkedin senders
Senders. Mail from LinkedIn is `linkedin` when it is a person's message,
else noise.
- linkedin

## linkedin messages
Phrases, on the sender and the subject, that mark a person's message.
- via linkedin
- just messaged you
- replied to your
- accepted your invitation
- sent you a message

## placement senders
Phrases, on the sender: your placement cell's addresses.
- placement-cell@college.example.org

## placement noise subjects
Patterns, on the subject: placement-cell mail that carries no news.
- ^(re:\s*)?(opportunity|bulletin|event)\b

## job alert subjects
Patterns, on the subject: job alerts are noise even from a firm you know.
- \b(new job opportunities|job alerts?|jobs? you may like|recommended jobs)\b

## noise senders
Senders that never carry news: newsletters, marketing, course notices.
- unstop
- educative
- codeforces
- codechef
- kaggle
- hyperskill
- leetcode
- github.com
- medium.com
- substack
- beehiiv
- discord
- zapier
- canva
- bookmyshow
- goodreads
- chess.com
- axis
- kayak
- ycombinator

## noise subjects
Patterns, on the subject.
- \b(otp|one-time password|verification code|security code|verify your|password reset)\b
- \b(survey|want to know what you think)\b

## rejection
Patterns, on the text with conditional clauses taken out.
- unfortunately|regret to inform|not selected|position has been filled|hiring freeze|revoked
- not (to |be )?(progress|proceed|mov|advanc)|won.t (be )?(able to )?(progress|proceed|mov)|not to continue
- (other|different|another) (candidate|applica)|(elected|decided) to move forward [^.]*with candidates
- (unable|not able|aren.t able) to (progress|proceed|move)|not (have )?a suitable opening
- not (looking for this role|a fit)|(don.t|do not) see (the|a strong)? ?(fit|match)|not in a position to

## conditional clauses
Patterns: a clause such as "if you are not selected, ..." describes the
process, not news, so the rejection and progress rules skip it.
- [^.!?]*\b(if you|if your|should you|should your|respond to (every|each))[^.!?]*

## not rejection subjects
Phrases, on the subject: a mail with one is never a rejection.
- verification

## offer
Phrases.
- pleased to offer you
- offer letter
- offer of employment
- extend an offer
- delighted to offer you

## reply subjects
Patterns, on the subject: a person writing back, unless the sender is a
robot or the text has an ack phrase.
- ^\s*re:

## done subjects
Phrases, on the subject: a test or form you finished.
- thanks for taking
- thank you for participating
- submission complete
- assessment completed
- completing the assessment
- received your assessment
- automatic reply

## test subjects
Patterns, on the subject: a test or interview.
- \b(test|testing|assessment|interview)\b

## not test subjects
Phrases taken out of the subject before the test subjects run.
- test automation
- testing automation

## ack subjects
Phrases, on the subject.
- application received
- received your
- thank you for applying
- thanks for applying
- successfully submitted
- application submitted
- application confirmation
- registration confirmation
- confirmation of your application
- we've got your application
- we've got it
- acknowledgement
- thank you for registering
- thank you for your application
- thanks for your application
- thank you for your interest
- thanks for your interest
- thank you from

## progress
Phrases, on the text with conditional clauses taken out.
- assessment
- hackerrank
- codility
- interview
- next step
- next stage
- next round
- coding challenge
- shortlisted
- case study
- online test
- onlinetest
- test link
- test credentials
- registration link
- invitation for
- problem statement
- take home test
- eligible for the next
- competition
- invites you to take
- cancelled
- rescheduled

## ack
Phrases.
- received your
- thank you for applying
- thanks for applying
- thank you for your application
- out of the office
- we have your email
- profile received
- will keep your resume
- review your resume
- thanks for your interest
- thank you for your interest
- thank you for your cv
- thank you for expressing
- forwarding your
- creating an account

## noise phrases
Phrases, on the body, that mark a newsletter.
- unsubscribe
- newsletter
- job notifications
- update your preferences

## robot senders
Patterns, on the sender.
- no-?reply|notifications?@|digest|support@|admin@|system
