CREATE TABLE IF NOT EXISTS applications (
  id INTEGER PRIMARY KEY,
  firm TEXT NOT NULL,
  role TEXT,
  city TEXT,
  channel TEXT NOT NULL CHECK (channel IN ('campus', 'off')),
  cv TEXT,
  status TEXT NOT NULL CHECK (status IN ('submitted', 'progress', 'offer', 'needs-you', 'skipped', 'closed')),
  note TEXT CHECK ((note IS NOT NULL) = (status IN ('progress', 'closed'))),  -- required by progress:<note> and closed:<note>, refused elsewhere
  url TEXT,
  remarks TEXT,
  applied_at TEXT,
  UNIQUE (firm COLLATE NOCASE, url)
);

CREATE TABLE IF NOT EXISTS messages (
  account TEXT NOT NULL,  -- the address it came in on, e.g. asha.rao@example.com
  uid INTEGER NOT NULL,
  thread_id TEXT,
  message_id TEXT,
  in_reply_to TEXT,
  sender TEXT,
  subject TEXT,
  snippet TEXT,
  date TEXT,  -- UTC
  class TEXT NOT NULL CHECK (class IN ('sent', 'noise', 'ack', 'bounce', 'linkedin', 'placecom', 'rejection', 'progress', 'offer', 'human-asks')),
  firm TEXT,
  start TEXT,  -- a progress mail's test or interview start, in the profile's time zone
  handled INTEGER NOT NULL DEFAULT 0,
  PRIMARY KEY (account, uid)
);

CREATE TABLE IF NOT EXISTS mailboxes (
  account TEXT PRIMARY KEY,  -- the address, as in messages
  uidvalidity TEXT NOT NULL,
  last_uid INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS jobs (
  id INTEGER PRIMARY KEY,
  board TEXT NOT NULL,  -- greenhouse, lever or ashby
  slug TEXT NOT NULL,   -- the firm's name on that board
  firm TEXT NOT NULL,
  title TEXT NOT NULL,
  location TEXT,
  url TEXT NOT NULL UNIQUE,
  seen_at TEXT NOT NULL,  -- the day it was first fetched
  status TEXT NOT NULL DEFAULT 'new' CHECK (status IN ('new', 'queued', 'applied', 'skipped'))
);

CREATE TABLE IF NOT EXISTS reviews (
  id INTEGER PRIMARY KEY,
  channel TEXT NOT NULL CHECK (channel IN ('email', 'dm', 'inmail', 'invite', 'reply', 'form')),
  firm TEXT NOT NULL,
  who TEXT NOT NULL,   -- the recipient: an address, a profile URL or a name
  cv TEXT,             -- the CV stem to attach, or NULL
  why TEXT NOT NULL,
  draft TEXT NOT NULL, -- the text as first queued
  text TEXT NOT NULL,  -- the text to send, after any edit
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'sent', 'dropped', 'failed')),
  note TEXT,           -- why a send failed
  created_at TEXT NOT NULL,
  sent_at TEXT
);

CREATE TABLE IF NOT EXISTS caps (
  name TEXT PRIMARY KEY,  -- email, dm, invite or firms
  n INTEGER NOT NULL
);
