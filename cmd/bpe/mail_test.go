package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"database/sql"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeMail is one message in a fake mailbox. Every address in it is made up.
type fakeMail struct {
	uid    int
	thread string
	date   time.Time // the server's internal date, which SINCE compares
	raw    string
}

// fakeBox is one account's [Gmail]/All Mail.
type fakeBox struct {
	validity string
	mails    []fakeMail
}

// fakeIMAP is a scripted IMAP server on loopback that speaks the subset bpe
// uses: LOGIN, EXAMINE, UID SEARCH, UID FETCH and LOGOUT, over TLS.
type fakeIMAP struct {
	mu      sync.Mutex
	boxes   map[string]*fakeBox // by login user
	pass    string
	log     []string              // every command received, without its tag
	fetches []int                 // how many UIDs each UID FETCH asked for
	stall   map[int]time.Duration // how long the server waits before sending each UID
}

// newFakeIMAP starts a fake server for the example profile's three
// addresses and points w at it.
func newFakeIMAP(t *testing.T, w *world) *fakeIMAP {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}, IsCA: true, BasicConstraintsValid: true,
		KeyUsage: x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	pool := x509.NewCertPool()
	pool.AddCert(cert)
	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{Certificates: []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	s := &fakeIMAP{pass: "example-app-password", boxes: map[string]*fakeBox{}}
	for _, a := range []string{"asha.rao@example.com", "asha.rao@college.example.org", "asha.rao@placement.example.org"} {
		s.boxes[a] = &fakeBox{validity: "1"}
	}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	w.IMAP, w.TLS, w.IMAPTimeout = ln.Addr().String(), &tls.Config{RootCAs: pool}, 5*time.Second
	return s
}

var (
	quotedArg = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)
	uidFrom   = regexp.MustCompile(`^UID SEARCH UID (\d+):\*$`)
	sinceArg  = regexp.MustCompile(`^UID SEARCH SINCE (\d{2}-\w{3}-\d{4})$`)
	fetchArg  = regexp.MustCompile(`^UID FETCH ([\d,]+) \(X-GM-THRID BODY\.PEEK\[\]\)$`)
)

func (s *fakeIMAP) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	say := func(f string, a ...any) { fmt.Fprintf(c, f+"\r\n", a...) }
	say("* OK fake IMAP ready")
	var box *fakeBox
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		tag, cmd, _ := strings.Cut(strings.TrimRight(line, "\r\n"), " ")
		s.mu.Lock()
		s.log = append(s.log, cmd)
		switch {
		case strings.HasPrefix(cmd, "LOGIN "):
			args := quotedArg.FindAllStringSubmatch(cmd, -1)
			if len(args) == 2 && s.boxes[args[0][1]] != nil && args[1][1] == s.pass {
				box = s.boxes[args[0][1]]
				say("%s OK logged in", tag)
			} else {
				say("%s NO [AUTHENTICATIONFAILED] Invalid credentials", tag)
			}
		case box == nil:
			say("%s BAD log in first", tag)
		case cmd == `EXAMINE "[Gmail]/All Mail"`:
			say("* %d EXISTS", len(box.mails))
			say("* OK [UIDVALIDITY %s] UIDs valid", box.validity)
			say("%s OK [READ-ONLY] examined", tag)
		case uidFrom.MatchString(cmd) || sinceArg.MatchString(cmd):
			var uids []string
			from, _ := strconv.Atoi(append(uidFrom.FindStringSubmatch(cmd), "", "")[1])
			for _, m := range box.mails {
				if since := sinceArg.FindStringSubmatch(cmd); since != nil {
					day, _ := time.Parse("02-Jan-2006", since[1])
					if !m.date.Before(day) {
						uids = append(uids, strconv.Itoa(m.uid))
					}
				} else if m.uid >= from {
					uids = append(uids, strconv.Itoa(m.uid))
				}
			}
			if len(uids) == 0 && from > 0 && len(box.mails) > 0 { // n:* always holds the highest UID
				uids = append(uids, strconv.Itoa(box.mails[len(box.mails)-1].uid))
			}
			say("* SEARCH %s", strings.Join(uids, " "))
			say("%s OK search done", tag)
		case fetchArg.MatchString(cmd):
			set := strings.Split(fetchArg.FindStringSubmatch(cmd)[1], ",")
			s.fetches = append(s.fetches, len(set))
			for i, m := range box.mails {
				if slices.Contains(set, strconv.Itoa(m.uid)) {
					time.Sleep(s.stall[m.uid])
					say("* %d FETCH (X-GM-THRID %s UID %d BODY[] {%d}\r\n%s)", i+1, m.thread, m.uid, len(m.raw), m.raw)
				}
			}
			say("%s OK fetch done", tag)
		case cmd == "LOGOUT":
			say("* BYE")
			say("%s OK bye", tag)
			s.mu.Unlock()
			return
		default:
			say("%s BAD unknown command", tag)
		}
		s.mu.Unlock()
	}
}

// add puts a plain-text mail into the account's box, dated day at 10:00 IST.
func (s *fakeIMAP) add(account string, uid int, day, from, subject, body string) {
	date, _ := time.Parse("2006-01-02 15:04 -0700", day+" 10:00 +0530")
	s.addRaw(account, uid, date, fmt.Sprintf("From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%d@mail.example.com>\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n\r\n%s\r\n", from, account, subject, date.Format(time.RFC1123Z), uid, body))
}

func (s *fakeIMAP) addRaw(account string, uid int, date time.Time, raw string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	b := s.boxes[account]
	b.mails = append(b.mails, fakeMail{uid: uid, thread: fmt.Sprint(1800000 + uid), date: date, raw: raw})
}

func (s *fakeIMAP) commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.log)
}

// query returns the rows of one query on the profile's database, each row's columns joined by " | ".
func query(t *testing.T, w world, q string) []string {
	db, err := sql.Open("sqlite", w.Profile+"/bpe.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	rows, err := db.Query(q)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out []string
	for rows.Next() {
		vals := make([]sql.NullString, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			t.Fatal(err)
		}
		var s []string
		for _, v := range vals {
			s = append(s, v.String)
		}
		out = append(out, strings.Join(s, " | "))
	}
	return out
}

const offcampus = "asha.rao@example.com"

func TestFirstPollFetchesSinceTheProfileDate(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 7, "2025-12-20", "Old News <old@news.example.com>", "Before the since date", "Too old.")
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	s.add(offcampus, 12, "2026-01-12", "Bo Chan <bo@globex.example.com>", "Hi again", "Any news?")
	out, code := bpe(w, "mail", "poll", "offcampus")
	if out != "offcampus 2\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want %q", out, code, "offcampus 2\n")
	}
	if cmds := s.commands(); !slices.Contains(cmds, `LOGIN "asha.rao@example.com" "example-app-password"`) ||
		!slices.Contains(cmds, `EXAMINE "[Gmail]/All Mail"`) || !slices.Contains(cmds, "UID SEARCH SINCE 01-Jan-2026") {
		t.Fatalf("commands %q: want a login, a read-only select and a search since the profile's mail_since", cmds)
	}
	if got := query(t, w, "SELECT account, uid, thread_id FROM messages ORDER BY uid"); !slices.Equal(got,
		[]string{offcampus + " | 9 | 1800009", offcampus + " | 12 | 1800012"}) {
		t.Fatalf("messages %q", got)
	}
}

func TestNextPollFetchesOnlyAboveTheLastUID(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	if out, _ := bpe(w, "mail", "poll", "offcampus"); out != "offcampus 0\n" {
		t.Fatalf("a poll with nothing new printed %q, want %q", out, "offcampus 0\n")
	}
	s.add(offcampus, 15, "2026-01-14", "Bo Chan <bo@globex.example.com>", "Hi", "Any news?")
	if out, _ := bpe(w, "mail", "poll", "offcampus"); out != "offcampus 1\n" {
		t.Fatalf("got %q, want %q", out, "offcampus 1\n")
	}
	if cmds := s.commands(); !slices.Contains(cmds, "UID SEARCH UID 10:*") || slices.Contains(cmds, "UID FETCH 9,15 (X-GM-THRID BODY.PEEK[])") {
		t.Fatalf("commands %q: want a search above the stored last UID", cmds)
	}
}

func TestPollFetchesInBatchesOfFifty(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	for uid := 1; uid <= 120; uid++ {
		s.add(offcampus, uid, "2026-01-10", "Ann Lee <ann@acme.example.com>", fmt.Sprint("Mail ", uid), "Are you free for a call?")
	}
	if out, _ := bpe(w, "mail", "poll", "offcampus"); out != "offcampus 120\n" {
		t.Fatalf("got %q, want %q", out, "offcampus 120\n")
	}
	if !slices.Equal(s.fetches, []int{50, 50, 20}) {
		t.Fatalf("fetch sizes %v, want [50 50 20]", s.fetches)
	}
}

func TestBackfillRefetchesSinceTheProfileDate(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	out, code := bpe(w, "mail", "poll", "--backfill", "offcampus")
	if out != "offcampus 0\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want %q: a refetch stores nothing twice", out, code, "offcampus 0\n")
	}
	if cmds := s.commands(); slices.Index(cmds[1:], "UID SEARCH SINCE 01-Jan-2026") < 0 || s.fetches[len(s.fetches)-1] != 1 {
		t.Fatalf("commands %q: want the backfill to search since mail_since again and refetch", cmds)
	}
}

func TestUIDValidityChangeStopsThatAccount(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	s.boxes[offcampus].validity = "2"
	s.add(offcampus, 30, "2026-01-14", "Bo Chan <bo@globex.example.com>", "Hi", "Any news?")
	s.add("asha.rao@college.example.org", 4, "2026-01-14", "Cy Dee <cy@initech.example.com>", "Hi", "Any news?")
	out, code := bpe(w, "mail", "poll", "offcampus", "campus")
	if want := "error: offcampus: UIDVALIDITY changed 1 -> 2, so its UIDs no longer match the stored mail; nothing fetched\ncampus 1\n"; out != want || code != 1 {
		t.Fatalf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
	if got := query(t, w, "SELECT account, uidvalidity, last_uid FROM mailboxes ORDER BY account"); !slices.Equal(got,
		[]string{"asha.rao@college.example.org | 1 | 4", offcampus + " | 1 | 9"}) {
		t.Fatalf("mailboxes %q: the changed account keeps its last UID", got)
	}
}

func TestIngestKeepsTheMailsFields(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	date := time.Date(2026, 1, 10, 9, 15, 0, 0, time.FixedZone("", 5*3600+1800))
	long := strings.Repeat("word ", 100)
	s.addRaw(offcampus, 3, date, "From: Ann Lee <ann@acme.example.com>\r\nSubject: =?UTF-8?Q?Caf=C3=A9_chat?=\r\n"+
		"Date: Sat, 10 Jan 2026 09:15:00 +0530\r\nMessage-ID: <m3@acme.example.com>\r\nIn-Reply-To: <a1@example.com>\r\n"+
		"Content-Type: text/plain; charset=utf-8\r\n\r\nHello   Asha,\r\n\r\n"+long+"\r\n")
	s.addRaw(offcampus, 4, date, "From: Bo Chan <bo@globex.example.com>\r\nSubject: Html only\r\nDate: Sat, 10 Jan 2026 09:15:00 +0530\r\n"+
		"MIME-Version: 1.0\r\nContent-Type: multipart/alternative; boundary=b1\r\n\r\n--b1\r\n"+
		"Content-Type: text/html; charset=utf-8\r\nContent-Transfer-Encoding: quoted-printable\r\n\r\n"+
		"<html><body><p>Are you <b>free</b> for a call?</p><p>R&amp;D team</p></body></html>\r\n--b1--\r\n")
	s.addRaw(offcampus, 5, date, "From: Cy Dee <cy@initech.example.com>\r\nSubject: Both\r\nDate: Sat, 10 Jan 2026 09:15:00 +0530\r\n"+
		"Content-Type: multipart/alternative; boundary=b2\r\n\r\n--b2\r\nContent-Type: text/plain\r\nContent-Transfer-Encoding: base64\r\n\r\n"+
		"UGxhaW4gd2lucw==\r\n--b2\r\nContent-Type: text/html\r\n\r\n<p>HTML loses</p>\r\n--b2--\r\n")
	bpe(w, "mail", "poll", "offcampus")
	got := query(t, w, "SELECT uid, message_id, in_reply_to, sender, subject, snippet, date FROM messages ORDER BY uid")
	snippet := ("Hello Asha, " + strings.TrimSpace(long))[:300]
	want := []string{
		"3 | <m3@acme.example.com> | <a1@example.com> | Ann Lee <ann@acme.example.com> | Café chat | " + snippet + " | 2026-01-10T03:45:00Z",
		"4 |  |  | Bo Chan <bo@globex.example.com> | Html only | Are you free for a call? R&D team | 2026-01-10T03:45:00Z",
		"5 |  |  | Cy Dee <cy@initech.example.com> | Both | Plain wins | 2026-01-10T03:45:00Z",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("messages\n%q\nwant\n%q", got, want)
	}
}

// corpus is a hand-written fake inbox: every class and every rule-order
// edge, each with the class it must get. Acme and Kayak are logged firms.
var corpus = []struct{ from, subject, body, class string }{
	{"Asha Rao <asha.rao@example.com>", "Application for SDE", "Please find my CV attached.", "sent"},
	{"Asha Rao <asha.rao@college.example.org>", "Fwd: Notes", "Forwarding between my own inboxes.", "sent"},
	{"Mail Delivery Subsystem <mailer-daemon@mail.example.com>", "Delivery Status Notification (Failure)", "Address not found.", "bounce"},
	{"Jane Doe via LinkedIn <messaging@linkedin.example.com>", "Jane just messaged you", "Hi Asha!", "linkedin"},
	{"LinkedIn <jobs-noreply@linkedin.example.com>", "5 new jobs for you", "Apply now.", "noise"},
	{"Placement Cell <placement-cell@college.example.org>", "Shortlist for Acme interviews", "See the list.", "placecom"},
	{"Placement Cell <placement-cell@college.example.org>", "Re: Bulletin for week 3", "Talks this week.", "noise"},
	{"Acme Careers <careers@acme.example.com>", "New job opportunities at Acme", "Roles you may like.", "noise"}, // a job alert, even from a known firm
	{"Kaggle <news@kaggle.example.com>", "Competition launch", "Join now.", "noise"},
	{"Ann Ng <ann@praxis.example.com>", "Quant role at Praxis", "Are you free for a call this week?", "human-asks"},   // axis is a noise sender; praxis is not
	{"Bo Ito <bo@canvaslabs.example.com>", "Role at Canvas Labs", "Are you free for a call this week?", "human-asks"}, // nor is canvaslabs, for canva
	{"Statements <statements@axis.bank.example.com>", "Your statement", "See attached.", "noise"},
	{"Hooli Careers <no-reply@hooli.example.com>", "Your verification code", "Your code is 4821.", "noise"},
	{"Acme Careers <no-reply@acme.example.com>", "Your verification code", "Your code is 4821.", "human-asks"}, // a known firm is never noise
	{"Talent <no-reply@kaggle.example.com>", "Next steps", "See you soon.", "noise"},
	{"Kayak Talent <no-reply@kayak.example.com>", "Next steps", "See you soon.", "progress"}, // a known sender overrides its noise domain
	{"Acme Talent <talent@acme.example.com>", "Your application to Acme", "Unfortunately, we have decided not to move forward.", "rejection"},
	{"Initech Hiring <hiring@initech.example.com>", "Initech coding round", "Please take the online test by Friday. If you are not selected, we will keep your resume on file.", "progress"},
	{"Ann Lee <ann@acme.example.com>", "Offer", "We are pleased to offer you the role.", "offer"},
	{"Bo Chan <bo@globex.example.com>", "Re: Referral at Globex", "Sure, send me your CV.", "human-asks"},
	{"Acme Assessments <tests@acme.example.com>", "Thanks for taking the Acme assessment", "Results soon.", "ack"},
	{"Acme Talent <talent@acme.example.com>", "Acme online assessment invitation", "Please complete it.", "progress"},
	{"Globex Jobs <jobs@globex.example.com>", "Test Automation Engineer role at Globex", "Hi Asha, are you open to a chat about this role?", "human-asks"},
	{"Acme Careers <careers@acme.example.com>", "Application received", "We will review it.", "ack"},
	{"Recruiter <recruiting@globex.example.com>", "Globex update", "You have been shortlisted for the next round.", "progress"},
	{"Hooli HR <hr@hooli.example.com>", "Hooli", "Thank you for your interest in Hooli.", "ack"},
	{"Hooli News <newsletter@hooli.example.com>", "This week at Hooli", "Read more. Unsubscribe.", "noise"},
	{"Acme <notifications@acme.example.com>", "An update from Acme", "Read more. Unsubscribe.", "human-asks"},
	{"Dee Park <dee@startup.example.com>", "Quick question", "Are you free for a call?", "human-asks"},
	{"Sasha Rao <sasha.rao@example.com>", "Quick question", "Are you free for a call?", "human-asks"},          // ends with the student's address, but is not it
	{"Acme and Kayak <deals@partners.example.com>", "Acme and Kayak", "Read more. Unsubscribe.", "human-asks"}, // two known firms are still known
}

// logFirms logs one application per firm, so the firms are known.
func logFirms(t *testing.T, w world, firms ...string) {
	for i, f := range firms {
		if out, _ := bpe(w, "add", "applications", f, "SDE", "Pune", fmt.Sprintf("https://jobs.example.com/%d", i), "CV_Software", "submitted"); !strings.HasPrefix(out, "added: ") {
			t.Fatal(out)
		}
	}
}

func TestCorpusClassifiesAllTenClasses(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	logFirms(t, w, "Acme", "Kayak")
	for i, m := range corpus {
		s.add(offcampus, i+1, "2026-01-10", m.from, m.subject, m.body)
	}
	bpe(w, "mail", "poll", "offcampus")
	got, classes := query(t, w, "SELECT class FROM messages ORDER BY uid"), map[string]bool{}
	for i, m := range corpus {
		classes[m.class] = true
		if i >= len(got) || got[i] != m.class {
			t.Errorf("%q / %q: got %q, want %q", m.from, m.subject, append(got, "")[min(i, len(got))], m.class)
		}
	}
	if len(classes) != 10 {
		t.Fatalf("the corpus covers %d classes, want all 10", len(classes))
	}
}

func TestProgressMailKeepsTheStartItNames(t *testing.T) {
	w := exampleWorld(t) // the example profile's time zone is Asia/Kolkata
	s := newFakeIMAP(t, &w)
	cases := []struct{ sent, body, start string }{
		{"2026-11-17", "The link expires on 19 November 2026 03:00 UTC.", "2026-11-19T08:30"},
		{"2026-11-17", "Your slot: Nov 20, 2026 at 11:00 PM GMT", "2026-11-21T04:30"},
		{"2026-11-17", "Starts 20 Nov 2026 5:00 PM IST sharp.", "2026-11-20T17:00"},
		{"2026-11-17", "---------- Forwarded message ---------\nFrom: Acme Talent <talent@acme.example.com>\nDate: Fri, 6 Nov 2026 at 18:54\n" +
			"Subject: Test\nTo: <asha.rao@example.com>\n\nTest start: 20-Nov-2026, 05:00 PM IST", "2026-11-20T17:00"}, // the forwarded header names no start
		{"2026-11-17", "See you 21 Nov 2026 at 3 pm.\n\nOn Fri, 6 Nov 2026 at 18:54, Ann <ann@acme.example.com> wrote:\n> Hi", "2026-11-21T15:00"},
		{"2026-11-17", "Interview Date: 5 Dec 2026 at 10:00 AM IST", "2026-12-05T10:00"}, // an invite's own Date line is no header
		{"2026-11-17", "Round 2\nDate: 5 Dec 2026, 10:00 AM\nVenue: online", "2026-12-05T10:00"},
		{"2026-12-20", "Can we talk on 3 Jan at 3 pm?", "2027-01-03T15:00"},                           // no year, more than 30 days back: next year
		{"2026-12-10", "Interview on 10 Nov at 3 pm", "2026-11-10T15:00"},                             // exactly 30 days back: this year
		{"2026-12-20", "Your interview is on 3 Jan, 1530 hrs", "2027-01-03"},                          // a 24-hour time is no year
		{"2026-11-17", "Assessment on Nov 20, 2026 14:00 PM", "2026-11-20"},                           // a bad time keeps its date
		{"2027-01-03", "Your assessment on 30 Dec at 4 pm has been rescheduled.", "2026-12-30T16:00"}, // last December, not next
		{"2026-11-21", "Your test is on 25 Nov.\n\nOn Fri, 20 Nov 2026 at 10:00, Asha Rao from Firm Recruiting <\nrecruiting@firm.example.com> wrote:\n> Hi", "2026-11-25"},
		{"2026-11-17", "The window opens 25 Nov 2026.", "2026-11-25"},
		{"2026-11-17", "Results by 30 Nov. The test is on 21 Nov 2026 at 10:00 am.", "2026-11-21T10:00"},
		{"2026-11-17", "Please take it this week.", ""},
	}
	for i, c := range cases {
		s.add(offcampus, i+1, c.sent, "Acme Talent <talent@acme.example.com>", "Acme online assessment", c.body)
	}
	bpe(w, "mail", "poll", "offcampus")
	got := query(t, w, "SELECT class, start FROM messages ORDER BY uid")
	for i, c := range cases {
		if want := "progress | " + c.start; i >= len(got) || got[i] != want {
			t.Errorf("%q: got %q, want %q", c.body, append(got, "")[min(i, len(got))], want)
		}
	}
}

func TestAnEditedRuleResortsOnlyUnhandledMail(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 1, "2026-01-10", "Dee Park <dee@startup.example.com>", "Quick question", "Are you free for a call?")
	s.add(offcampus, 2, "2026-01-10", "Eve Kim <eve@startup.example.com>", "Quick question", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	query(t, w, "UPDATE messages SET handled = 1 WHERE uid = 1 RETURNING uid") // the student dealt with it
	f, err := os.OpenFile(filepath.Join(w.Profile, "mail-rules.md"), os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("\n## ack\n- free for a call\n")
	f.Close()
	if out, code := bpe(w, "mail", "poll", "--backfill", "offcampus"); out != "offcampus 0\n" || code != 0 {
		t.Fatalf("got %q (exit %d)", out, code)
	}
	if got := query(t, w, "SELECT uid, class, handled FROM messages ORDER BY uid"); !slices.Equal(got, []string{"1 | human-asks | 1", "2 | ack | 0"}) {
		t.Fatalf("got %q: the new phrase re-sorts the unhandled mail only", got)
	}
}

func TestABadRulesFileStopsThePollBeforeItConnects(t *testing.T) {
	for _, c := range []struct{ rules, want string }{
		{"## spam\n- x\n", `error: mail-rules.md line 1: no section "spam"; the sections are ack, ack subjects, `},
		{"## bounce\n- (unclosed\n", "error: mail-rules.md line 2: error parsing regexp: missing closing ): `(unclosed`\n"},
	} {
		w := exampleWorld(t)
		s := newFakeIMAP(t, &w)
		os.WriteFile(filepath.Join(w.Profile, "mail-rules.md"), []byte(c.rules), 0o644)
		if out, code := bpe(w, "mail", "poll"); !strings.HasPrefix(out, c.want) || code != 1 || len(s.commands()) > 0 {
			t.Errorf("got %q (exit %d, %d commands), want %q", out, code, len(s.commands()), c.want)
		}
	}
}

func TestEachMailNamesAtMostOneLoggedFirm(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	logFirms(t, w, "Acme", "Initech", "Hooli Labs", "Goldman Sachs", "Goldman Sachs AM")
	cases := []struct{ from, subject, firm string }{
		{"Ann Lee <ann@mail.example.com>", "Acme interview on Friday", "Acme"},                       // a whole word in the subject
		{"Bo Chan <bo@hoolilabs.example.com>", "Next round", "Hooli Labs"},                           // a sender-domain label
		{"Cy Dee <cy@mail.example.com>", "Goldman Sachs AM interview", "Goldman Sachs AM"},           // the hit inside another is dropped
		{"Dee Park <dee@mail.example.com>", "Acme and Initech coding round", ""},                     // two firms: never a guess
		{"Eve Kim <eve@mail.example.com>", "Acmes and Initechnology interview", ""},                  // not whole words
		{"Mail Delivery Subsystem <mailer-daemon@mail.example.com>", "Undeliverable: Acme", ""},      // bounce
		{"Placement Cell <placement-cell@college.example.org>", "Shortlist for Acme interviews", ""}, // placecom
	}
	for i, c := range cases {
		s.add(offcampus, i+1, "2026-01-10", c.from, c.subject, "See you then.")
	}
	bpe(w, "mail", "poll", "offcampus")
	got := query(t, w, "SELECT firm FROM messages ORDER BY uid")
	for i, c := range cases {
		if i >= len(got) || got[i] != c.firm {
			t.Errorf("%q / %q: got firm %q, want %q", c.from, c.subject, append(got, "")[min(i, len(got))], c.firm)
		}
	}
}

func TestPollWithNoAccountTakesEveryProfileAddress(t *testing.T) {
	w := exampleWorld(t)
	newFakeIMAP(t, &w)
	p := filepath.Join(w.Profile, "details.toml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "[links]", "alumni = \"asha.rao@alumni.example.org\"\n\n[links]", 1)), 0o644)
	if out, _ := bpe(w, "mail", "poll"); !strings.Contains(out, "error: alumni: no emails.alumni in details.toml or no MAIL_PASSWORD_ALUMNI in secrets.env\n") {
		t.Fatalf("got %q: want the fourth [emails] address polled too", out)
	}
}

func TestAPersonAlreadyInTheStoreIsNeverNoise(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 1, "2026-01-10", "Raj Iyer <raj@mail.example.net>", "Quick question", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	s.add(offcampus, 2, "2026-01-11", "Raj Iyer <RAJ@mail.example.net>", "Picks for you", "Read more. Unsubscribe.")
	s.add(offcampus, 3, "2026-01-11", "Picks <picks@mail.example.net>", "Picks for you", "Read more. Unsubscribe.")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT uid, class FROM messages ORDER BY uid"); !slices.Equal(got, []string{"1 | human-asks", "2 | human-asks", "3 | noise"}) {
		t.Fatalf("got %q: a sender who already wrote is never noise", got)
	}
}

func TestAStartOnAClockChangeDayKeepsItsWallTime(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	p := filepath.Join(w.Profile, "details.toml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), `"Asia/Kolkata"`, `"Europe/London"`, 1)), 0o644)
	s.add(offcampus, 1, "2026-03-20", "Acme Talent <talent@acme.example.com>", "Acme interview", "See you on 29 Mar 2026 at 10:00.")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT start FROM messages"); !slices.Equal(got, []string{"2026-03-29T10:00"}) {
		t.Fatalf("got %q: the clocks go forward that day, but 10:00 is still 10:00", got)
	}
}

func TestBackfillMayComeAfterTheAccounts(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	if out, code := bpe(w, "mail", "poll", "offcampus", "--backfill"); out != "offcampus 0\n" || code != 0 || s.fetches[len(s.fetches)-1] != 1 {
		t.Fatalf("got %q (exit %d), fetches %v: want a backfill of offcampus", out, code, s.fetches)
	}
}

func TestANewNameForAnAddressRefetchesNothing(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 9, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	p := filepath.Join(w.Profile, "details.toml")
	b, _ := os.ReadFile(p)
	os.WriteFile(p, []byte(strings.Replace(string(b), "[links]", "alerts = \"asha.rao@example.com\"\n\n[links]", 1)), 0o644)
	os.WriteFile(filepath.Join(w.Profile, "secrets.env"), []byte("MAIL_PASSWORD_ALERTS=example-app-password\n"), 0o644)
	if out, _ := bpe(w, "mail", "poll", "alerts"); out != "alerts 0\n" {
		t.Fatalf("got %q: the address's mail is already stored", out)
	}
	if got := query(t, w, "SELECT count(*) FROM messages"); !slices.Equal(got, []string{"1"}) {
		t.Fatalf("%q messages, want 1", got)
	}
}

func TestTheTimeoutIsForSilenceNotTheWholeFetch(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	w.IMAPTimeout, s.stall = 300*time.Millisecond, map[int]time.Duration{}
	for uid := 1; uid <= 6; uid++ {
		s.add(offcampus, uid, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
		s.stall[uid] = 100 * time.Millisecond // a big batch: slow in all, never silent for long
	}
	if out, code := bpe(w, "mail", "poll", "offcampus"); out != "offcampus 6\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want %q", out, code, "offcampus 6\n")
	}
}

func TestAStalledBatchSaysWhatWasStoredBeforeIt(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	w.IMAPTimeout, s.stall = 300*time.Millisecond, map[int]time.Duration{55: time.Second}
	for uid := 1; uid <= 60; uid++ {
		s.add(offcampus, uid, "2026-01-10", "Ann Lee <ann@acme.example.com>", "Hello", "Are you free for a call?")
	}
	out, code := bpe(w, "mail", "poll", "offcampus")
	if !strings.HasPrefix(out, "error: offcampus: ") || !strings.HasSuffix(out, "i/o timeout; 50 stored before it\n") || code != 1 {
		t.Fatalf("got %q (exit %d): want the timeout and the 50 stored", out, code)
	}
	if got := query(t, w, "SELECT count(*), max(last_uid) FROM messages, mailboxes"); !slices.Equal(got, []string{"50 | 50"}) {
		t.Fatalf("got %q: want the first batch kept and the next poll to start after it", got)
	}
}

func TestAnHTMLOnlyMailIsSortedOnWhatItSays(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	date := time.Date(2026, 1, 10, 9, 15, 0, 0, time.UTC)
	s.addRaw(offcampus, 1, date, "From: Acme Careers <careers@acme.example.com>\r\nSubject: Your application\r\nDate: Sat, 10 Jan 2026 09:15:00 +0000\r\n"+
		"Content-Type: text/html; charset=utf-8\r\n\r\n<html><head><style>"+strings.Repeat("p { margin: 0 } ", 100)+"</style>"+
		"<!--[if mso]><table>"+strings.Repeat("x ", 300)+"</table><![endif]--></head><body><script>var a = 1;</script>"+
		"<p>Unfortunately, we have decided to move on.</p></body></html>\r\n")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT class FROM messages"); !slices.Equal(got, []string{"rejection"}) {
		t.Fatalf("got %q: styles, scripts and comments are not the message", got)
	}
}

func TestAMailWithNoSenderMakesNoOneKnown(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 1, "2026-01-10", "", "Quick question", "Are you free for a call?")
	bpe(w, "mail", "poll", "offcampus")
	s.add(offcampus, 2, "2026-01-11", "", "Picks for you", "Read more. Unsubscribe.")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT uid, class FROM messages ORDER BY uid"); !slices.Equal(got, []string{"1 | human-asks", "2 | noise"}) {
		t.Fatalf("got %q: an empty From line is nobody", got)
	}
}

func TestAnHTMLReplyKeepsItsLinesAndAMessyTypeKeepsItsKind(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	date := time.Date(2026, 11, 21, 9, 15, 0, 0, time.UTC)
	head := "From: Acme Talent <talent@acme.example.com>\r\nSubject: Acme online assessment\r\nDate: Sat, 21 Nov 2026 09:15:00 +0000\r\nContent-Type: "
	s.addRaw(offcampus, 1, date, head+"text/html\r\n\r\n<div>Your test is on 25 Nov.</div><br>From: HR &lt;hr@acme.example.com&gt;<br>Sent: Friday, November 20, 2026 10:00 AM<br>Subject: Test\r\n")
	s.addRaw(offcampus, 2, date, head+"text/html; charset\r\n\r\n<p>Your test is on 26 Nov.</p>\r\n")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT start, snippet FROM messages ORDER BY uid"); len(got) != 2 || got[0][:10] != "2026-11-25" || !strings.HasPrefix(got[1], "2026-11-26 | Your test") {
		t.Fatalf("got %q: a quoted header block in HTML is still quoted, and text/html with a bad parameter is still HTML", got)
	}
}

func TestARobotThatOnceAckedIsStillNoise(t *testing.T) {
	w := exampleWorld(t)
	s := newFakeIMAP(t, &w)
	s.add(offcampus, 1, "2026-01-10", "Hiring Desk <no-reply@hiring.example.com>", "Thank you for applying", "We received your application.")
	bpe(w, "mail", "poll", "offcampus")
	s.add(offcampus, 2, "2026-01-11", "Hiring Desk <no-reply@hiring.example.com>", "Take our survey", "Tell us how we did.")
	bpe(w, "mail", "poll", "offcampus")
	if got := query(t, w, "SELECT uid, class FROM messages ORDER BY uid"); !slices.Equal(got, []string{"1 | ack", "2 | noise"}) {
		t.Fatalf("got %q: only a person who wrote is known, not a robot that acked", got)
	}
}
