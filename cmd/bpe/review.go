package main

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// defaultCaps are the daily send limits: emails, LinkedIn DMs (InMail
// included), invites, and new firms reached by any of them. Forms are
// never capped.
var defaultCaps = map[string]int{"email": 15, "dm": 40, "invite": 20, "firms": 20}

// review runs the approval queue. Nothing goes out without a yes:
//
//	bpe review add <channel> <firm> <who> <cv|-> <why> <file>
//	bpe review [status]
//	bpe review approve|drop <id>...
//	bpe review edit <id> <file>
//	bpe review sent|failed <id> [why]
func review(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	if len(args) == 0 {
		args = []string{"pending"}
	}
	if verb := args[0]; len(args) == 1 && slices.Contains([]string{"pending", "approved", "sent", "dropped", "failed"}, verb) {
		rs, err := store.Reviews(db, verb)
		if err != nil {
			return "error: " + err.Error()
		}
		if len(rs) == 0 {
			return "no " + verb + " reviews"
		}
		var out []string
		for _, r := range rs {
			cv := r.CV
			if cv == "" {
				cv = "no CV"
			}
			out = append(out, fmt.Sprintf("[%d] %s · %s · %s · %s\nwhy: %s\n%s\n", r.ID, r.Who, r.Firm, r.Channel, cv, r.Why, r.Text))
		}
		return strings.TrimSpace(strings.Join(out, "\n"))
	}
	switch verb := args[0]; verb {
	case "add":
		if len(args) != 7 {
			return "error: want bpe review add <channel> <firm> <who> <cv|-> <why> <file>"
		}
		channel, firm, who, cv, why, file := args[1], args[2], args[3], args[4], args[5], args[6]
		if channel == "reply" {
			firm = "-"
		}
		checkArgs := []string{channel, firm, file}
		if cv != "-" {
			checkArgs = append(checkArgs, cv)
		} else {
			cv = ""
		}
		if res := msgCheck(w, checkArgs); res != "ok" {
			return prefixErrors(res)
		}
		if firm != "-" {
			sets, err := loadFirmSets(w)
			if err != nil {
				return "error: " + err.Error()
			}
			state, reason := sets.state(firm)
			if state == "closed" || (state == "special" && channel != "form") {
				return "error: " + firm + " is " + state + ": " + reason
			}
		}
		b, _ := os.ReadFile(file)
		text := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
		if strings.Contains(text, "FILL-ME") {
			return "error: the draft holds a FILL-ME value; ask for it first"
		}
		if strings.TrimSpace(who) == "" || strings.TrimSpace(why) == "" {
			return "error: name who it goes to and why"
		}
		if firm == "-" {
			firm = "(thread)"
		}
		id, err := store.AddReview(db, store.Review{Channel: channel, Firm: firm, Who: who, CV: cv, Why: why, Text: text,
			CreatedAt: w.Now().Format(time.DateOnly)})
		if err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("review %d pending", id) + backup(w.Profile, "Queue "+channel+": "+firm, "bpe.db")
	case "approve", "drop":
		if len(args) < 2 {
			return "error: want bpe review " + verb + " <id>..."
		}
		status := map[string]string{"approve": "approved", "drop": "dropped"}[verb]
		var out []string
		for _, s := range args[1:] {
			r, err := pendingReview(db, s, "pending")
			if err != nil {
				return "error: " + err.Error()
			}
			if err := store.SetReview(db, r.ID, status, "", "", ""); err != nil {
				return "error: " + err.Error()
			}
			out = append(out, fmt.Sprintf("review %d %s", r.ID, status))
		}
		return strings.Join(out, "\n") + backup(w.Profile, "Review "+status, "bpe.db")
	case "edit":
		if len(args) != 3 {
			return "error: want bpe review edit <id> <file>"
		}
		r, err := pendingReview(db, args[1], "pending")
		if err != nil {
			return "error: " + err.Error()
		}
		firm := r.Firm
		if r.Channel == "reply" {
			firm = "-"
		}
		checkArgs := []string{r.Channel, firm, args[2]}
		if r.CV != "" {
			checkArgs = append(checkArgs, r.CV)
		}
		if res := msgCheck(w, checkArgs); res != "ok" {
			return prefixErrors(res)
		}
		b, _ := os.ReadFile(args[2])
		if err := store.SetReview(db, r.ID, "pending", strings.TrimSpace(string(b)), "", ""); err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("review %d edited, still pending", r.ID) + backup(w.Profile, "Edit review", "bpe.db")
	case "sent", "failed":
		if len(args) < 2 {
			return "error: want bpe review " + verb + " <id> [why]"
		}
		r, err := pendingReview(db, args[1], "approved")
		if err != nil {
			return "error: " + err.Error()
		}
		if verb == "sent" {
			if msg := capProblem(w, db, r); msg != "" {
				return msg
			}
		}
		why := strings.Join(args[2:], " ")
		if err := store.SetReview(db, r.ID, verb, "", why, w.Now().Format(time.DateOnly)); err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("review %d %s", r.ID, verb) + backup(w.Profile, "Review "+verb, "bpe.db")
	}
	return "error: no review command " + args[0]
}

func prefixErrors(res string) string {
	var out []string
	for _, l := range strings.Split(res, "\n") {
		if !strings.HasPrefix(l, "error:") {
			l = "error: " + l
		}
		out = append(out, l)
	}
	return strings.Join(out, "\n")
}

// pendingReview is the review with that id, which must have the status.
func pendingReview(db, id, status string) (store.Review, error) {
	n, err := strconv.Atoi(id)
	if err != nil {
		return store.Review{}, fmt.Errorf("not a review id: %s", id)
	}
	r, err := store.GetReview(db, n)
	if err != nil {
		return r, err
	}
	if r.Status != status {
		return r, fmt.Errorf("review %d is %s", r.ID, r.Status)
	}
	return r, nil
}

// limits are today's daily limits, the student's overrides applied.
func limits(db string) (map[string]int, error) {
	over, err := store.Caps(db)
	if err != nil {
		return nil, err
	}
	out := map[string]int{}
	for k, v := range defaultCaps {
		out[k] = v
	}
	for k, v := range over {
		out[k] = v
	}
	return out, nil
}

// capProblem is an error line when sending r today would pass a limit.
func capProblem(w world, db string, r store.Review) string {
	if r.Channel == "form" || r.Channel == "reply" {
		return ""
	}
	lim, err := limits(db)
	if err != nil {
		return "error: " + err.Error()
	}
	used, err := store.SentOn(db, w.Now().Format(time.DateOnly))
	if err != nil {
		return "error: " + err.Error()
	}
	name := r.Channel
	if name == "inmail" {
		name = "dm"
	}
	n := used[name]
	if name == "dm" {
		n = used["dm"] + used["inmail"]
	}
	if n >= lim[name] {
		return fmt.Sprintf("error: daily %s limit reached (%d); try tomorrow", name, lim[name])
	}
	rs, err := store.Reviews(db, "sent")
	if err != nil {
		return "error: " + err.Error()
	}
	reached := slices.ContainsFunc(rs, func(x store.Review) bool { return strings.EqualFold(x.Firm, r.Firm) && x.Channel != "form" })
	if !reached && used["firms"] >= lim["firms"] {
		return fmt.Sprintf("error: daily new-firm limit reached (%d); try tomorrow", lim["firms"])
	}
	return ""
}

// caps prints today's sends against each limit, or sets one: bpe caps
// [name n].
func caps(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	db := filepath.Join(w.Profile, "bpe.db")
	if len(args) == 2 {
		n, err := strconv.Atoi(args[1])
		if _, known := defaultCaps[args[0]]; !known || err != nil || n < 0 {
			return "error: want bpe caps <email|dm|invite|firms> <n>"
		}
		if err := store.SetCap(db, args[0], n); err != nil {
			return "error: " + err.Error()
		}
		return fmt.Sprintf("%s limit %d", args[0], n)
	}
	if len(args) != 0 {
		return "error: want bpe caps, or bpe caps <name> <n>"
	}
	lim, err := limits(db)
	if err != nil {
		return "error: " + err.Error()
	}
	used, err := store.SentOn(db, w.Now().Format(time.DateOnly))
	if err != nil {
		return "error: " + err.Error()
	}
	used["dm"] += used["inmail"]
	var out []string
	for _, k := range []string{"email", "dm", "invite", "firms"} {
		out = append(out, fmt.Sprintf("%s %d/%d", k, used[k], lim[k]))
	}
	return strings.Join(out, "\n")
}

// send sends one approved email from the off-campus account over SMTP with
// TLS, the CV attached: bpe send <id> [--dry-run]. Other channels are sent
// by hand and recorded with bpe review sent.
func send(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	dry := slices.Contains(args, "--dry-run")
	args = slices.DeleteFunc(slices.Clone(args), func(a string) bool { return a == "--dry-run" })
	if len(args) != 1 {
		return "error: want bpe send <id> [--dry-run]"
	}
	db := filepath.Join(w.Profile, "bpe.db")
	r, err := pendingReview(db, args[0], "approved")
	if err != nil {
		return "error: " + err.Error()
	}
	if r.Channel != "email" {
		return "error: review " + args[0] + " is a " + r.Channel + "; send it by hand, then bpe review sent " + args[0]
	}
	to, err := mail.ParseAddress(r.Who)
	if err != nil {
		return "error: review " + args[0] + ": who is not an address: " + r.Who
	}
	subj, body, ok := strings.Cut(r.Text, "\n")
	s, hasSubject := strings.CutPrefix(strings.TrimSpace(subj), "Subject:")
	if !ok || !hasSubject || strings.TrimSpace(s) == "" {
		return "error: review " + args[0] + ": the first line must be Subject: ..."
	}
	subj, body = strings.TrimSpace(s), strings.TrimSpace(body)+"\n"
	if done, err := store.Emailed(db, r.Firm); err != nil {
		return "error: " + err.Error()
	} else if done {
		return "error: " + r.Firm + " was already cold-emailed; follow up in that thread instead"
	}
	if msg := capProblem(w, db, r); msg != "" {
		return msg
	}
	d, err := details(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	from := d["emails.offcampus"]
	if from == "" || strings.Contains(from, "FILL-ME") {
		return "error: details.toml: emails.offcampus is not set"
	}
	var cvPDF []byte
	cvName := ""
	if r.CV != "" {
		if cvPDF, err = os.ReadFile(filepath.Join(w.Profile, "cv", r.CV+".pdf")); err != nil {
			return "error: CV " + r.CV + ": " + err.Error()
		}
		cvName = strings.ReplaceAll(strings.TrimSpace(d["name"]), " ", "_") + "_CV.pdf"
	}
	msg := buildMail(d["name"], from, to, subj, body, cvName, cvPDF, w.Now())
	if dry {
		head, _, _ := strings.Cut(string(msg), "\r\n\r\n")
		att := ""
		if cvName != "" {
			att = "\nattach: " + cvName + " (" + r.CV + ")"
		}
		return "would send:\n" + strings.ReplaceAll(head, "\r\n", "\n") + att + "\n\n" + body
	}
	sec, err := secrets(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	pass := strings.ReplaceAll(sec["MAIL_PASSWORD_OFFCAMPUS"], " ", "")
	if pass == "" {
		return "error: secrets.env: MAIL_PASSWORD_OFFCAMPUS is empty; make a Gmail app password and paste it there"
	}
	day := w.Now().Format(time.DateOnly)
	if err := smtpSend(w, from, pass, to.Address, msg); err != nil {
		store.SetReview(db, r.ID, "failed", "", err.Error(), day)
		return "error: send failed, review " + args[0] + " marked failed: " + err.Error() + backup(w.Profile, "Send failed: "+r.Firm, "bpe.db")
	}
	if err := store.SetReview(db, r.ID, "sent", "", "", day); err != nil {
		return "error: sent, but not recorded: " + err.Error()
	}
	logged := addApplication(w, []string{r.Firm, "Cold email", "-", "mailto:" + to.Address, orDash(r.CV), "submitted", "via email; review " + args[0]})
	return "sent: review " + args[0] + " to " + to.Address + "\n" + logged
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// buildMail is one RFC 5322 message, plain text, with the CV attached when
// there is one.
func buildMail(name, from string, to *mail.Address, subject, body, attName string, att []byte, now time.Time) []byte {
	var b bytes.Buffer
	h := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, v) }
	h("From", (&mail.Address{Name: name, Address: from}).String())
	h("To", to.String())
	h("Subject", mime.QEncoding.Encode("utf-8", subject))
	h("Date", now.Format(time.RFC1123Z))
	var id [12]byte
	rand.Read(id[:])
	h("Message-ID", fmt.Sprintf("<%x@%s>", id, domainOf(from)))
	h("MIME-Version", "1.0")
	text := strings.ReplaceAll(strings.ReplaceAll(body, "\r\n", "\n"), "\n", "\r\n")
	if att == nil {
		h("Content-Type", `text/plain; charset="utf-8"`)
		h("Content-Transfer-Encoding", "8bit")
		b.WriteString("\r\n" + text)
		return b.Bytes()
	}
	boundary := fmt.Sprintf("bpe-%x", id)
	h("Content-Type", `multipart/mixed; boundary="`+boundary+`"`)
	b.WriteString("\r\n--" + boundary + "\r\n")
	b.WriteString("Content-Type: text/plain; charset=\"utf-8\"\r\nContent-Transfer-Encoding: 8bit\r\n\r\n" + text + "\r\n")
	b.WriteString("--" + boundary + "\r\n")
	b.WriteString("Content-Type: application/pdf; name=\"" + attName + "\"\r\nContent-Transfer-Encoding: base64\r\n")
	b.WriteString("Content-Disposition: attachment; filename=\"" + attName + "\"\r\n\r\n")
	enc := base64.StdEncoding.EncodeToString(att)
	for len(enc) > 76 {
		b.WriteString(enc[:76] + "\r\n")
		enc = enc[76:]
	}
	b.WriteString(enc + "\r\n--" + boundary + "--\r\n")
	return b.Bytes()
}

func domainOf(addr string) string {
	_, d, _ := strings.Cut(addr, "@")
	return d
}

// smtpSend delivers one message over implicit TLS (port 465).
func smtpSend(w world, from, pass, to string, msg []byte) error {
	host, _, err := net.SplitHostPort(w.SMTP)
	if err != nil {
		return err
	}
	cfg := w.TLS
	if cfg == nil {
		cfg = &tls.Config{}
	}
	cfg = cfg.Clone()
	if cfg.ServerName == "" {
		cfg.ServerName = host
	}
	conn, err := tls.DialWithDialer(&net.Dialer{Timeout: 30 * time.Second}, "tcp", w.SMTP, cfg)
	if err != nil {
		return err
	}
	c, err := smtp.NewClient(conn, host)
	if err != nil {
		conn.Close()
		return err
	}
	defer c.Close()
	if err := c.Auth(smtp.PlainAuth("", from, pass, host)); err != nil {
		return err
	}
	if err := c.Mail(from); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}
	wc, err := c.Data()
	if err != nil {
		return err
	}
	if _, err := wc.Write(msg); err != nil {
		return err
	}
	if err := wc.Close(); err != nil {
		return err
	}
	return c.Quit()
}
