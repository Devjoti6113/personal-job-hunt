package main

import (
	"bufio"
	"cmp"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	stdhtml "html"
	"io"
	"maps"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// mailPoll fetches each account's new mail over IMAP, read-only, and
// stores it sorted: bpe mail poll [--backfill] [account...]. An account is
// a field under [emails] in details.toml; the default is every one. Its
// app password is MAIL_PASSWORD_<ACCOUNT> in secrets.env. It prints
// "<account> <n new>" per account, after one error line per failure.
func mailPoll(w world, args []string) string {
	backfill := slices.Contains(args, "--backfill")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--backfill" })
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	s, err := secrets(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	sinceDay, err := time.Parse(time.DateOnly, d["mail_since"])
	if err != nil {
		return "error: details.toml: mail_since must be a date like 2026-10-01"
	}
	accounts := args
	if len(accounts) == 0 {
		var seen []string
		for _, k := range slices.Sorted(maps.Keys(d)) {
			a, ok := strings.CutPrefix(k, "emails.")
			if addr := d[k]; ok && addr != "" && !slices.Contains(seen, addr) { // one address doing two jobs is one mailbox
				seen = append(seen, addr)
				accounts = append(accounts, a)
			}
		}
	}
	db := filepath.Join(w.Profile, "bpe.db")
	srt := sorter{now: w.Now()}
	if srt.loc, err = zone(d); err != nil {
		return "error: " + err.Error()
	}
	if srt.rules, err = loadMailRules(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	if srt.firms, err = store.Firms(db); err != nil {
		return "error: " + err.Error()
	}
	senders, err := store.Senders(db, "human-asks")
	if err != nil {
		return "error: " + err.Error()
	}
	for _, from := range senders {
		if a := address(from); a != "" {
			srt.people = append(srt.people, a)
		}
	}
	for k, v := range d {
		if strings.HasPrefix(k, "emails.") && v != "" {
			srt.me = append(srt.me, v)
		}
	}
	var fails, done []string
	for _, a := range accounts {
		user, pass := d["emails."+a], strings.ReplaceAll(s["MAIL_PASSWORD_"+strings.ToUpper(a)], " ", "") // Google shows it in groups of four
		if user == "" || pass == "" {
			fails = append(fails, "error: "+a+": no emails."+a+" in details.toml or no MAIL_PASSWORD_"+strings.ToUpper(a)+" in secrets.env")
			continue
		}
		n, err := pollAccount(w, db, &srt, a, user, pass, sinceDay.Format("02-Jan-2006"), backfill)
		if err != nil {
			if n > 0 {
				err = fmt.Errorf("%w; %d stored before it", err, n)
			}
			fails = append(fails, "error: "+a+": "+err.Error())
			continue
		}
		done = append(done, fmt.Sprintf("%s %d", a, n))
	}
	return strings.Join(append(fails, done...), "\n") + backup(w.Profile, "Poll mail", "bpe.db")
}

// pollAccount stores one account's mail above its last UID, or since the
// since date on its first poll or a backfill, and returns how many were new.
func pollAccount(w world, db string, srt *sorter, account, user, pass, since string, backfill bool) (int, error) {
	c, err := dialIMAP(w)
	if err != nil {
		return 0, err
	}
	defer c.close()
	if _, err := c.cmd("LOGIN " + imapQuote(user) + " " + imapQuote(pass)); err != nil {
		return 0, err
	}
	resp, err := c.cmd(`EXAMINE "[Gmail]/All Mail"`) // EXAMINE is SELECT, read-only
	if err != nil {
		return 0, err
	}
	var validity string
	for _, r := range resp {
		if m := uidValidity.FindStringSubmatch(r.text); m != nil {
			validity = m[1]
		}
	}
	stored, last, err := store.Mailbox(db, user) // by address, so renaming a field refetches nothing
	if err != nil {
		return 0, err
	}
	if stored != "" && stored != validity { // the UIDs were renumbered: fetching by UID would skip or repeat mail
		return 0, fmt.Errorf("UIDVALIDITY changed %s -> %s, so its UIDs no longer match the stored mail; nothing fetched", stored, validity)
	}
	search := "UID SEARCH UID " + strconv.Itoa(last+1) + ":*"
	if backfill || last == 0 {
		search, last = "UID SEARCH SINCE "+since, 0
	}
	resp, err = c.cmd(search)
	if err != nil {
		return 0, err
	}
	var uids []string
	for _, r := range resp {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(r.text), "* SEARCH"); ok {
			for _, u := range strings.Fields(rest) {
				if n, err := strconv.Atoi(u); err == nil && n > last { // n:* holds the highest UID even when it is lower
					uids = append(uids, u)
				}
			}
		}
	}
	added := 0
	for i := 0; i < len(uids) || i == 0; i += 50 {
		var ms []store.Message
		if len(uids) > 0 {
			resp, err := c.cmd("UID FETCH " + strings.Join(uids[i:min(i+50, len(uids))], ",") + " (X-GM-THRID BODY.PEEK[])")
			if err != nil {
				return added, err
			}
			for _, r := range resp {
				uid, thread := fetchUID.FindStringSubmatch(r.text), fetchThread.FindStringSubmatch(r.text)
				if uid == nil || len(r.literals) == 0 {
					continue
				}
				m := srt.ingest(r.literals[0])
				m.UID, _ = strconv.Atoi(uid[1])
				if thread != nil {
					m.Thread = thread[1]
				}
				ms = append(ms, m)
			}
		}
		n, err := store.AddMessages(db, user, validity, ms) // the first batch also records the UIDVALIDITY
		if err != nil {
			return added, err
		}
		added += n
	}
	c.cmd("LOGOUT")
	return added, nil
}

var (
	uidValidity = regexp.MustCompile(`\[UIDVALIDITY (\d+)\]`)
	fetchUID    = regexp.MustCompile(`\bUID (\d+)`)
	fetchThread = regexp.MustCompile(`\bX-GM-THRID (\d+)`)
	literalEnd  = regexp.MustCompile(`\{(\d+)\}\r?\n$`)
)

// imapConn is one IMAP connection: just the commands bpe needs.
type imapConn struct {
	conn net.Conn
	r    *bufio.Reader
	tag  int
}

// imapResponse is one untagged response line and the literals it carries.
type imapResponse struct {
	text     string
	literals []string
}

// idleConn fails a read or write after the server is silent for timeout,
// however long a big fetch takes in all.
type idleConn struct {
	net.Conn
	timeout time.Duration
}

func (c idleConn) Read(b []byte) (int, error) {
	c.SetDeadline(time.Now().Add(c.timeout)) // the network's own clock, not the world's
	return c.Conn.Read(b)
}

func (c idleConn) Write(b []byte) (int, error) {
	c.SetDeadline(time.Now().Add(c.timeout))
	return c.Conn.Write(b)
}

func dialIMAP(w world) (*imapConn, error) {
	tc, err := tls.DialWithDialer(&net.Dialer{Timeout: w.IMAPTimeout}, "tcp", w.IMAP, w.TLS)
	if err != nil {
		return nil, err
	}
	conn := idleConn{tc, w.IMAPTimeout}
	c := &imapConn{conn: conn, r: bufio.NewReader(conn)}
	if greet, err := c.read(); err != nil {
		conn.Close()
		return nil, err
	} else if !strings.HasPrefix(greet.text, "* OK") {
		conn.Close()
		return nil, errors.New("IMAP server said: " + strings.TrimSpace(greet.text))
	}
	return c, nil
}

func (c *imapConn) close() { c.conn.Close() }

// read reads one response line, with any literals ({n} then n bytes) in it.
func (c *imapConn) read() (imapResponse, error) {
	var r imapResponse
	for {
		line, err := c.r.ReadString('\n')
		if err != nil {
			return r, err
		}
		r.text += line
		m := literalEnd.FindStringSubmatch(line)
		if m == nil {
			return r, nil
		}
		n, _ := strconv.Atoi(m[1])
		b := make([]byte, n)
		if _, err := io.ReadFull(c.r, b); err != nil {
			return r, err
		}
		r.literals = append(r.literals, string(b))
	}
}

// cmd sends one command and returns its untagged responses, or the
// server's complaint when it doesn't answer OK.
func (c *imapConn) cmd(command string) ([]imapResponse, error) {
	c.tag++
	tag := "a" + strconv.Itoa(c.tag)
	if _, err := fmt.Fprintf(c.conn, "%s %s\r\n", tag, command); err != nil {
		return nil, err
	}
	var untagged []imapResponse
	for {
		r, err := c.read()
		if err != nil {
			return nil, err
		}
		if rest, ok := strings.CutPrefix(r.text, tag+" "); ok {
			if !strings.HasPrefix(rest, "OK") {
				verb, _, _ := strings.Cut(command, " ")
				return nil, errors.New(verb + " failed: " + strings.TrimSpace(rest))
			}
			return untagged, nil
		}
		untagged = append(untagged, r)
	}
}

// imapQuote makes s one IMAP quoted string.
func imapQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"`
}

// parsedMail is one mail's headers and text: its plain-text part, else
// its HTML part with the tags stripped.
type parsedMail struct {
	sender, subject, messageID, inReplyTo string
	text                                  string    // with its lines, so a quoted header stays one line
	body                                  string    // text as one line
	date                                  time.Time // zero when the mail has no readable Date
}

var (
	blockTags = regexp.MustCompile(`(?i)<(?:br|/?p|/?div|/?tr|/?li)\b[^>]*>`)                           // each starts a line, as quoted headers need
	tags      = regexp.MustCompile(`(?is)<(?:style|script)\b.*?</(?:style|script)>|<!--.*?-->|<[^>]*>`) // a style, script or comment is no text
	decoder   = &mime.WordDecoder{}
)

// parseMail reads one raw mail.
func parseMail(raw string) parsedMail {
	msg, err := mail.ReadMessage(strings.NewReader(raw))
	if err != nil {
		return parsedMail{}
	}
	h := func(k string) string {
		v := msg.Header.Get(k)
		if d, err := decoder.DecodeHeader(v); err == nil {
			v = d
		}
		return strings.Join(strings.Fields(v), " ")
	}
	m := parsedMail{sender: h("From"), subject: h("Subject"), messageID: h("Message-ID"), inReplyTo: h("In-Reply-To")}
	m.date, _ = msg.Header.Date()
	plain, html := bodyParts(msg.Header.Get("Content-Type"), msg.Header.Get("Content-Transfer-Encoding"), msg.Body)
	if plain == "" {
		plain = stdhtml.UnescapeString(tags.ReplaceAllString(blockTags.ReplaceAllString(html, "\n"), " "))
	}
	m.text, m.body = plain, strings.Join(strings.Fields(plain), " ")
	return m
}

// bodyParts finds the first plain-text and the first HTML part of a body,
// decoded. Attachments don't count.
// ponytail: text is taken as UTF-8 whatever its charset; decode others if a real mail needs it.
func bodyParts(contentType, encoding string, body io.Reader) (plain, html string) {
	mt, params, _ := mime.ParseMediaType(contentType)
	if mt == "" {
		mt = "text/plain" // a mail without a Content-Type is plain text; a bad parameter keeps its type
	}
	if strings.HasPrefix(mt, "multipart/") {
		parts := multipart.NewReader(body, params["boundary"])
		for {
			p, err := parts.NextPart()
			if err != nil {
				return plain, html
			}
			if strings.HasPrefix(strings.ToLower(p.Header.Get("Content-Disposition")), "attachment") {
				continue
			}
			pl, ht := bodyParts(p.Header.Get("Content-Type"), p.Header.Get("Content-Transfer-Encoding"), p)
			plain, html = cmp.Or(plain, pl), cmp.Or(html, ht)
		}
	}
	switch strings.ToLower(strings.TrimSpace(encoding)) {
	case "base64":
		body = base64.NewDecoder(base64.StdEncoding, body)
	case "quoted-printable":
		body = quotedprintable.NewReader(body)
	}
	b, _ := io.ReadAll(body)
	switch mt {
	case "text/plain":
		return string(b), ""
	case "text/html":
		return "", string(b)
	}
	return "", ""
}

// notFirms are the classes of mail that no firm sends: the student's own,
// bounces, LinkedIn and the placement cell.
var notFirms = []string{"sent", "bounce", "linkedin", "placecom"}

// sorter is what sorting a mail needs from the profile and the store.
type sorter struct {
	rules  *mailRules
	me     []string // the student's own addresses
	firms  []string // every logged firm
	people []string // the address of everyone whose mail waited for a reply
	loc    *time.Location
	now    time.Time // a mail without a date was sent now
}

// ingest reads one raw mail into a message, sorted, with the firm it is
// from. Mail that names LinkedIn, the placement cell or the student gets
// no firm.
func (srt *sorter) ingest(raw string) store.Message {
	m := parseMail(raw)
	known := len(firmHits(srt.firms, m.sender, "")) > 0 || slices.Contains(srt.people, address(m.sender))
	msg := store.Message{MessageID: m.messageID, InReplyTo: m.inReplyTo, Sender: m.sender, Subject: m.subject,
		Class: classify(srt.rules, srt.me, known, m.sender, m.subject, m.body)}
	if !slices.Contains(notFirms, msg.Class) {
		msg.Firm = firmOf(srt.firms, m.sender, m.subject)
	}
	if r := []rune(m.body); len(r) > 300 {
		msg.Snippet = string(r[:300])
	} else {
		msg.Snippet = m.body
	}
	sent := srt.now
	if !m.date.IsZero() {
		msg.Date, sent = m.date.UTC().Format(time.RFC3339), m.date
	}
	if msg.Class == "progress" {
		msg.Start = when(m.subject+"\n"+m.text, sent, srt.loc)
	}
	return msg
}
