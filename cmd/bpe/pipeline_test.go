package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeBoards serves one firm on each board and 404s the rest.
func fakeBoards(t *testing.T, w *world) {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/boards/acmelabs/jobs", func(rw http.ResponseWriter, r *http.Request) {
		fmt.Fprint(rw, `{"jobs":[
			{"title":"Software Engineer, New Grad","absolute_url":"https://jobs.example.com/gh/1","location":{"name":"Bengaluru, India"}},
			{"title":"Senior Software Engineer","absolute_url":"https://jobs.example.com/gh/2","location":{"name":"Bengaluru, India"}},
			{"title":"Software Engineer","absolute_url":"https://jobs.example.com/gh/3","location":{"name":"Remote - Ireland"}},
			{"title":"Recruiting Coordinator","absolute_url":"https://jobs.example.com/gh/4","location":{"name":"Pune, India"}}]}`)
	})
	mux.HandleFunc("/v0/postings/globex", func(rw http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "curl/8" {
			http.Error(rw, "forbidden", 403)
			return
		}
		fmt.Fprint(rw, `[{"text":"SDE Intern","hostedUrl":"https://jobs.example.com/lv/1","categories":{"location":"Remote, India"}}]`)
	})
	mux.HandleFunc("/posting-api/job-board/initrode", func(rw http.ResponseWriter, r *http.Request) {
		fmt.Fprint(rw, `{"jobs":[{"title":"Quant Researcher","location":"Mumbai","jobUrl":"https://jobs.example.com/ab/1","isListed":true},
			{"title":"Quant Trader","location":"Mumbai","jobUrl":"https://jobs.example.com/ab/2","isListed":false}]}`)
	})
	mux.HandleFunc("/posting-api/job-board/examplecap", func(rw http.ResponseWriter, r *http.Request) {
		fmt.Fprint(rw, `{"jobs":[{"title":"Quant Researcher","location":"Mumbai","jobUrl":"https://jobs.example.com/ab/9","isListed":true}]}`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	w.Boards = map[string]string{"greenhouse": srv.URL, "lever": srv.URL, "ashby": srv.URL}
}

const watchFile = `# boards
## firms
- Acme Labs: greenhouse:acmelabs
- Globex: lever:globex
- Initrode: ashby:initrode
- Example Capital: ashby:examplecap
- Gone Inc: greenhouse:goneinc

## roles
- software engineer
- sde
- quant

## exclude
- senior

## locations
- india
- bengaluru
- mumbai
- remote + india
`

func TestJobsFetchKeepsFittingRolesOnce(t *testing.T) {
	w := exampleWorld(t)
	fakeBoards(t, &w)
	write(t, w, "boards.md", watchFile)
	bpe(w, "setup")
	out, code := bpe(w, "jobs", "fetch")
	for _, want := range []string{
		"error: Gone Inc: greenhouse:goneinc not found; fix boards.md",
		"[1] Acme Labs | Software Engineer, New Grad | Bengaluru, India | https://jobs.example.com/gh/1",
		"[2] Globex | SDE Intern | Remote, India | https://jobs.example.com/lv/1",
		"[3] Initrode | Quant Researcher | Mumbai | https://jobs.example.com/ab/1",
		"3 new of 3 fitting roles across 5 firms",
	} {
		if !strings.Contains(out, want+"\n") {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "Senior") || strings.Contains(out, "Ireland") || strings.Contains(out, "Quant Trader") || strings.Contains(out, "examplecap") ||
		strings.Contains(out, "ab/9") {
		t.Errorf("a role that doesn't fit, or a closed firm's, got through:\n%s", out)
	}
	if code != 1 {
		t.Errorf("exit %d, want 1 for the board that failed", code)
	}
	if out, _ := bpe(w, "jobs", "fetch"); !strings.Contains(out, "0 new of 3 fitting roles") {
		t.Errorf("second fetch: %q", out)
	}
}

func TestJobsAppliedLogsTheApplicationOnce(t *testing.T) {
	w := exampleWorld(t)
	fakeBoards(t, &w)
	write(t, w, "boards.md", watchFile)
	bpe(w, "setup")
	bpe(w, "jobs", "fetch")
	out, code := bpe(w, "jobs", "applied", "1", "CV_Software")
	if !strings.Contains(out, "added: 2026-01-15 | Acme Labs | Software Engineer, New Grad | Bengaluru, India | https://jobs.example.com/gh/1 | CV_Software | submitted | via greenhouse; job 1") ||
		!strings.Contains(out, "job 1 applied") || code != 0 {
		t.Fatalf("got %q (exit %d)", out, code)
	}
	if out, _ := bpe(w, "jobs"); strings.Contains(out, "[1]") {
		t.Errorf("applied job still listed as new: %q", out)
	}
	if out, _ := bpe(w, "add", "applications", "Acme Labs", "SDE", "Pune", "https://jobs.example.com/gh/1", "CV_Software", "submitted"); !strings.HasPrefix(out, "already logged") {
		t.Errorf("second apply: %q", out)
	}
	if out, _ := bpe(w, "jobs", "applied", "2", "CV_Nope"); !strings.HasPrefix(out, "error: no CV CV_Nope") {
		t.Errorf("unknown CV: %q", out)
	}
}

func TestBoardListsEveryRoleUnfiltered(t *testing.T) {
	w := exampleWorld(t)
	fakeBoards(t, &w)
	out, _ := bpe(w, "board", "greenhouse:acmelabs")
	if strings.Count(out, "\n") != 4 || !strings.Contains(out, "greenhouse | Senior Software Engineer | Bengaluru, India | https://jobs.example.com/gh/2\n") {
		t.Errorf("got %q", out)
	}
	if out, _ := bpe(w, "board", "greenhouse:goneinc"); out != "no open roles\n" {
		t.Errorf("404: got %q", out)
	}
	if out, _ := bpe(w, "board", "monster:x"); !strings.HasPrefix(out, "error: want <board>:<slug>") {
		t.Errorf("unknown board: got %q", out)
	}
}

// fakeSMTP is a TLS SMTP server that accepts one password and records
// every message.
type fakeSMTP struct {
	mu   sync.Mutex
	pass string
	got  []string
	fail bool // refuse every recipient
}

func newFakeSMTP(t *testing.T, w *world) *fakeSMTP {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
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
	s := &fakeSMTP{pass: "example-app-password"}
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	w.SMTP, w.TLS = ln.Addr().String(), &tls.Config{RootCAs: pool, ServerName: "127.0.0.1"}
	return s
}

func (s *fakeSMTP) serve(c net.Conn) {
	defer c.Close()
	r := bufio.NewReader(c)
	say := func(l string) { fmt.Fprint(c, l+"\r\n") }
	say("220 fake")
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		cmd := strings.ToUpper(strings.TrimSpace(line))
		switch {
		case strings.HasPrefix(cmd, "EHLO"):
			say("250-fake")
			say("250 AUTH PLAIN")
		case strings.HasPrefix(cmd, "AUTH PLAIN"):
			if !strings.Contains(decode(strings.Fields(strings.TrimSpace(line))[2]), s.pass) {
				say("535 bad password")
				continue
			}
			say("235 ok")
		case strings.HasPrefix(cmd, "MAIL"):
			say("250 ok")
		case strings.HasPrefix(cmd, "RCPT"):
			if s.fail {
				say("550 no such user")
				continue
			}
			say("250 ok")
		case cmd == "DATA":
			say("354 go")
			var msg strings.Builder
			for {
				l, err := r.ReadString('\n')
				if err != nil {
					return
				}
				if l == ".\r\n" {
					break
				}
				msg.WriteString(l)
			}
			s.mu.Lock()
			s.got = append(s.got, msg.String())
			s.mu.Unlock()
			say("250 queued")
		case cmd == "QUIT":
			say("221 bye")
			return
		default:
			say("250 ok")
		}
	}
}

func decode(s string) string {
	b, _ := base64.StdEncoding.DecodeString(s)
	return string(b)
}

func draft(t *testing.T, text string) string {
	p := filepath.Join(t.TempDir(), "draft.txt")
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

const plainEmail = "Subject: Backend roles for new graduates\n\nHi Priya,\n\nI am a final-year student. Is the backend team hiring new graduates this year?\n\nAsha Rao\n"

func TestReviewSendLifecycle(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	smtpd := newFakeSMTP(t, &w)
	out, code := bpe(w, "review", "add", "email", "Acme Labs", "Priya <priya@acme.example.com>", "CV_Software", "hiring manager", draft(t, plainEmail))
	if out != "review 1 pending\n" || code != 0 {
		t.Fatalf("add: got %q (exit %d)", out, code)
	}
	if out, _ := bpe(w, "send", "1"); out != "error: review 1 is pending\n" {
		t.Errorf("send before approval: %q", out)
	}
	bpe(w, "review", "approve", "1")
	out, _ = bpe(w, "send", "1", "--dry-run")
	if !strings.HasPrefix(out, "would send:\n") || !strings.Contains(out, "To: \"Priya\" <priya@acme.example.com>") ||
		!strings.Contains(out, "attach: Asha_Rao_CV.pdf (CV_Software)") || len(smtpd.got) != 0 {
		t.Errorf("dry run: %q", out)
	}
	out, code = bpe(w, "send", "1")
	if !strings.HasPrefix(out, "sent: review 1 to priya@acme.example.com\nadded: 2026-01-15 | Acme Labs | Cold email | - | mailto:priya@acme.example.com") || code != 0 {
		t.Fatalf("send: got %q (exit %d)", out, code)
	}
	if len(smtpd.got) != 1 || !strings.Contains(smtpd.got[0], "Subject: Backend roles for new graduates") ||
		!strings.Contains(smtpd.got[0], `filename="Asha_Rao_CV.pdf"`) {
		t.Errorf("server got %q", smtpd.got)
	}
	bpe(w, "review", "add", "email", "Acme Labs", "ravi@acme.example.com", "CV_Software", "second contact", draft(t, plainEmail))
	bpe(w, "review", "approve", "2")
	if out, _ := bpe(w, "send", "2"); !strings.HasPrefix(out, "error: Acme Labs was already cold-emailed") {
		t.Errorf("second cold email: %q", out)
	}
}

func TestReviewRefusesFlatteryAndFillMe(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	if out, code := bpe(w, "review", "add", "email", "Acme Labs", "priya@acme.example.com", "-", "x",
		draft(t, "Subject: Hi\n\nI hope you are well. I am passionate about your esteemed firm.\n")); !strings.HasPrefix(out, "error: ") || code != 1 {
		t.Errorf("flattery: %q (exit %d)", out, code)
	}
	if out, _ := bpe(w, "review", "add", "dm", "Acme Labs", "Priya", "-", "x", draft(t, "Hi Priya, my phone is FILL-ME. Is the team hiring?\n")); !strings.HasPrefix(out, "error: the draft holds a FILL-ME") {
		t.Errorf("FILL-ME: %q", out)
	}
	if out, _ := bpe(w, "review"); out != "no pending reviews\n" {
		t.Errorf("queue: %q", out)
	}
}

func TestDailyLimitStopsTheNextSendAndFailuresCount(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	smtpd := newFakeSMTP(t, &w)
	bpe(w, "caps", "email", "1")
	smtpd.fail = true
	bpe(w, "review", "add", "email", "Acme Labs", "priya@acme.example.com", "CV_Software", "x", draft(t, plainEmail))
	bpe(w, "review", "approve", "1")
	if out, code := bpe(w, "send", "1"); !strings.HasPrefix(out, "error: send failed, review 1 marked failed") || code != 1 {
		t.Errorf("failed send: %q", out)
	}
	smtpd.fail = false
	bpe(w, "review", "add", "email", "Hooli", "sam@hooli.example.com", "CV_Software", "x", draft(t, plainEmail))
	bpe(w, "review", "approve", "2")
	if out, _ := bpe(w, "send", "2"); out != "error: daily email limit reached (1); try tomorrow\n" {
		t.Errorf("over the limit: %q", out)
	}
	if out, _ := bpe(w, "caps"); !strings.HasPrefix(out, "email 1/1\ndm 0/40\ninvite 0/20\nfirms 1/20") {
		t.Errorf("caps: %q", out)
	}
}

func TestReviewSentByHandForOtherChannels(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	bpe(w, "review", "add", "dm", "Acme Labs", "https://linkedin.example.com/in/priya", "-", "engineer on the team",
		draft(t, "Hi Priya, I am a final-year student. Is your team hiring new graduates?\n"))
	if out, _ := bpe(w, "send", "1"); !strings.HasPrefix(out, "error: review 1 is pending") {
		t.Errorf("got %q", out)
	}
	bpe(w, "review", "approve", "1")
	if out, _ := bpe(w, "send", "1"); !strings.HasPrefix(out, "error: review 1 is a dm; send it by hand") {
		t.Errorf("got %q", out)
	}
	if out, _ := bpe(w, "review", "sent", "1"); out != "review 1 sent\n" {
		t.Errorf("got %q", out)
	}
	if out, _ := bpe(w, "review", "frob"); out != "error: no review command frob\n" {
		t.Errorf("got %q", out)
	}
}

func TestReviewRefusesClosedAndSpecialFirms(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	dm := draft(t, "Hi Sam, I am a final-year student. Is your team hiring new graduates?\n")
	if out, code := bpe(w, "review", "add", "dm", "Initech", "https://linkedin.example.com/in/sam", "-", "x", dm); !strings.HasPrefix(out, "error: Initech is special: referral only") || code != 1 {
		t.Errorf("special: %q", out)
	}
	if out, _ := bpe(w, "review", "add", "dm", "ECap", "https://linkedin.example.com/in/sam", "-", "x", dm); !strings.HasPrefix(out, "error: ") {
		t.Errorf("closed via alias: %q", out)
	}
}
