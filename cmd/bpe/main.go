// Command bpe is the pipeline's one command. Every verb runs through run,
// so tests drive it exactly as a user does, with a fake world.
package main

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// world is everything bpe touches outside itself.
type world struct {
	Profile     string // the profile folder: profile/ under the project folder
	Now         func() time.Time
	Pdftotext   string            // the pdftotext command that extracts CV text
	IMAP        string            // the mailbox: an IMAP server's host:port, spoken to over TLS
	TLS         *tls.Config       // nil trusts the system's certificates
	IMAPTimeout time.Duration     // how long the mailbox may stay silent
	HTTP        *http.Client      // nil means a 15 s timeout client
	Boards      map[string]string // a job board's API host by board name; missing ones use the real host
	SMTP        string            // the outgoing mail server's host:port, spoken to over TLS
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, world{Profile: "profile", Now: time.Now, Pdftotext: "pdftotext", IMAP: "imap.gmail.com:993", IMAPTimeout: 60 * time.Second, SMTP: "smtp.gmail.com:465"}))
}

const usage = `usage:
  bpe add applications <firm> <role> <city> <url> <cv> <status> [remarks]
  bpe get <field>   one field from profile/details.toml, e.g. emails.offcampus
  bpe answer <topic>   the saved answer whose question best matches
  bpe answer add <question> <answer>   save an answer, replacing one to the same question
  bpe answer-map <label>...   JSON {label: answer|null}, for filling a form
  bpe firm <name>   the firm's state and why: special, closed, campus, B, protected or C
  bpe firms <state>   every known firm in that state, one per line
  bpe mail poll [--backfill] [account...]   fetch new mail, read-only, and sort it; --backfill refetches since mail_since
  bpe msg check <channel> <firm|-> <file> [CV]   one line per problem in a draft, or ok; channel: email, dm, inmail, invite, reply, form or campus
  bpe board <board>:<slug>   one firm's open roles on greenhouse, lever or ashby, unfiltered
  bpe jobs fetch   fetch every firm in profile/boards.md and print the new roles that fit
  bpe jobs [new|queued|applied|skipped]   list stored jobs
  bpe jobs skip|queue <id>...   mark jobs; bpe jobs applied <id> <cv> also logs the application
  bpe review add <channel> <firm> <who> <cv|-> <why> <file>   check a draft and queue it for approval
  bpe review [pending|approved|sent|dropped|failed]   list the queue
  bpe review approve|drop <id>...   decide; bpe review edit <id> <file> replaces the text
  bpe caps [name n]   today's sends against the daily limits, or set one: email, dm, invite, firms
  bpe send <id> [--dry-run]   send an approved email; dm, invite, inmail and form are marked with bpe review sent <id>
  bpe review sent|failed <id> [why]   record a send done by hand
  bpe setup   set up the store, then extract each CV's text beside its PDF in profile/cv/
  bpe check   what is missing from the setup, then the guards, gofmt, go vet and all tests`

// run executes one command and returns its exit code: 1 when the output
// starts with "error:" or a check found something, 2 for an unknown command.
func run(args []string, out io.Writer, w world) int {
	var msg string
	failed := false // a check that found something
	switch {
	case len(args) >= 8 && len(args) <= 9 && args[0] == "add" && args[1] == "applications":
		msg = addApplication(w, args[2:])
	case len(args) == 2 && args[0] == "get":
		msg = get(w.Profile, args[1])
	case len(args) == 4 && args[0] == "answer" && args[1] == "add":
		msg = addAnswer(w.Profile, args[2], args[3])
	case len(args) >= 2 && args[0] == "answer-map":
		msg = answerMap(w.Profile, args[1:])
	case len(args) == 2 && args[0] == "answer" && args[1] != "add":
		msg = answer(w.Profile, args[1])
	case len(args) == 1 && args[0] == "setup":
		msg = setup(w)
	case len(args) == 1 && args[0] == "check":
		msg = check(w)
	case len(args) == 2 && args[0] == "firm":
		msg = firm(w, args[1])
	case len(args) == 2 && args[0] == "firms":
		msg = firms(w, args[1])
	case len(args) >= 2 && args[0] == "mail" && args[1] == "poll":
		msg = mailPoll(w, args[2:])
	case len(args) == 2 && args[0] == "board":
		msg = boardList(w, args[1])
	case len(args) >= 1 && args[0] == "jobs":
		msg = jobs(w, args[1:])
	case len(args) >= 1 && args[0] == "review":
		msg = review(w, args[1:])
	case len(args) >= 1 && args[0] == "caps":
		msg = caps(w, args[1:])
	case len(args) >= 2 && args[0] == "send":
		msg = send(w, args[1:])
	case len(args) >= 5 && len(args) <= 6 && args[0] == "msg" && args[1] == "check":
		msg = msgCheck(w, args[2:])
		failed = msg != "ok"
	default:
		fmt.Fprintln(out, usage)
		return 2
	}
	fmt.Fprintln(out, msg)
	if failed || strings.HasPrefix(msg, "error:") { // not a firm named Errorsoft at the top of a list
		return 1
	}
	return 0
}

// addApplication logs one off-campus application:
// <firm> <role> <city> <url> <cv> <status> [remarks]. The fields, as
// printed: date | firm | role | city | url | cv | status | remarks.
func addApplication(w world, args []string) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	f := append(append([]string{w.Now().Format(time.DateOnly)}, args...), "")[:8] // remarks default to ""
	status, note, _ := strings.Cut(f[6], ":")
	err := store.AddApplication(filepath.Join(w.Profile, "bpe.db"), store.Application{
		Date: f[0], Firm: f[1], Role: f[2], City: f[3], URL: f[4], CV: f[5], Status: status, Note: note, Remarks: f[7]})
	if errors.Is(err, store.ErrLogged) {
		return "already logged: " + f[1] + " " + f[4]
	}
	if err != nil {
		return "error: " + err.Error()
	}
	return "added: " + strings.Join(f, " | ") + backup(w.Profile, "Log application: "+f[1], "bpe.db")
}

// needProfile says plainly when bpe runs where there is no profile/ folder.
func needProfile(profile string) error {
	if fi, err := os.Stat(profile); err != nil || !fi.IsDir() {
		return errors.New("no profile/ folder here; run bpe from the project folder")
	}
	return nil
}

// check checks the student's setup, then runs the contributor checks in
// the project folder: the guards, gofmt, go vet and all tests. It prints one error
// line per failure, or "ok".
func check(w world) string {
	dir, fails := filepath.Dir(w.Profile), setupProblems(w)
	fails = append(fails, guards(dir)...)
	sh := func(name string, args ...string) (string, bool) {
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		b, err := cmd.CombinedOutput()
		return strings.TrimSpace(string(b)), err == nil
	}
	if out, ok := sh("gofmt", "-l", "."); !ok {
		fails = append(fails, "error: gofmt: "+out)
	} else if out != "" {
		for _, f := range strings.Split(out, "\n") {
			fails = append(fails, "error: gofmt: "+f+" needs formatting")
		}
	}
	if out, ok := sh("go", "vet", "./..."); !ok {
		fails = append(fails, "error: go vet:\n"+out)
	}
	if out, ok := sh("go", "test", "./..."); !ok {
		fails = append(fails, "error: go test:\n"+out)
	}
	if fails == nil {
		return "ok"
	}
	return strings.Join(fails, "\n")
}

// backup commits the given files in profile/ when profile/ is its own git
// repository and they changed, then pushes when it has a remote, so the
// student's data keeps a history. Each verb calls it after a write that
// succeeded. It returns "" or, when git fails, a newline and one warning
// line; the write itself still stands.
func backup(profile, subject string, names ...string) string {
	if _, err := os.Stat(filepath.Join(profile, ".git")); err != nil {
		return ""
	}
	resolved := func(p string) string { // absolute and links resolved, so paths compare; "" if p is missing
		p, _ = filepath.Abs(p)
		p, _ = filepath.EvalSymlinks(p)
		return p
	}
	var files []string // what changed on disk: a linked file's target, never the link
	for _, f := range names {
		target := resolved(filepath.Join(profile, f))
		if target == "" { // gone: git may still have a deletion to commit, under its folder's real name
			dir := resolved(filepath.Join(profile, filepath.Dir(f)))
			if dir == "" { // its folder is gone too
				files = append(files, f)
				continue
			}
			target = filepath.Join(dir, filepath.Base(f))
		}
		if rel, err := filepath.Rel(resolved(profile), target); err == nil && filepath.IsLocal(rel) {
			files = append(files, rel)
		} // else it lives outside profile/, so it isn't the profile's to back up
	}
	if len(files) == 0 {
		return ""
	}
	var env []string
	for _, kv := range os.Environ() {
		// A GIT_DIR or `git -c` config from a hook would point git at another repository than profile/,
		// or bring that repository's settings along.
		if k, _, _ := strings.Cut(kv, "="); !slices.Contains([]string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE",
			"GIT_COMMON_DIR", "GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_NAMESPACE", "GIT_PREFIX",
			"GIT_CONFIG_PARAMETERS", "GIT_CONFIG_COUNT", "GIT_QUARANTINE_PATH"}, k) {
			env = append(env, kv)
		}
	}
	if abs, err := filepath.Abs(profile); err == nil {
		// A broken profile/.git must not send git up to a repository above it.
		env = append(env, "GIT_CEILING_DIRECTORIES="+filepath.Dir(abs))
	}
	// ponytail: ssh or gpg may still ask on a terminal and stall bpe; add a timeout if that bites.
	env = append(env, "GIT_TERMINAL_PROMPT=0") // git never asks for a password
	literal := func(paths []string) []string { // a CV named CV[1].pdf matches only itself
		var specs []string
		for _, p := range paths {
			specs = append(specs, ":(literal)"+p)
		}
		return specs
	}
	git := func(args ...string) ([]byte, error) {
		cmd := exec.Command("git", append([]string{"-C", profile}, args...)...)
		cmd.Env = env
		return cmd.Output()
	}
	why := func(err error) string { // git's complaint: its first error line, else its first line
		var e *exec.ExitError
		if !errors.As(err, &e) {
			return err.Error()
		}
		lines := strings.Split(strings.TrimSpace(string(e.Stderr)), "\n")
		for _, line := range lines {
			if line = strings.TrimSpace(line); strings.HasPrefix(line, "error:") || strings.HasPrefix(line, "fatal:") ||
				strings.HasPrefix(line, "! ") { // a push's rejection comes after a "To <remote>" line
				return strings.Join(strings.Fields(line), " ")
			}
		}
		if lines[0] != "" {
			return lines[0]
		}
		return err.Error()
	}
	var addErr error
	for _, f := range files {
		if _, err := git(append([]string{"add", "-A", "--"}, literal([]string{f})...)...); err != nil {
			// A file neither on disk nor tracked fails too, but has nothing to commit.
			_, statErr := os.Lstat(filepath.Join(profile, f))
			if tracked, _ := git(append([]string{"ls-files", "--"}, literal([]string{f})...)...); statErr == nil || len(tracked) > 0 {
				addErr = err
				break
			}
		}
	}
	staged, err := git(append([]string{"diff", "--cached", "--name-only", "-z", "--"}, literal(files)...)...)
	if err != nil {
		return "\nwarning: profile/ not backed up: git diff: " + why(err)
	}
	if len(staged) == 0 && addErr == nil {
		return ""
	}
	paths := strings.Split(strings.TrimSuffix(string(staged), "\x00"), "\x00")
	unstage := func() { // put these paths back to HEAD in the index, so nothing of bpe's waits to be committed
		if len(staged) > 0 {
			git(append([]string{"reset", "-q", "--"}, literal(paths)...)...)
		}
	}
	if addErr != nil {
		unstage()
		return "\nwarning: profile/ not backed up: git add: " + why(addErr)
	}
	subject = strings.Join(strings.Fields(subject), " ") // one line, even from a multi-line answer
	if r := []rune(subject); len(r) > 50 {
		// ponytail: a long firm or question loses its tail; shorten the name instead if that hides too much.
		subject = strings.TrimSpace(string(r[:50]))
	}
	if _, err := git(append([]string{"commit", "-q", "-m", subject, "--"}, literal(paths)...)...); err != nil {
		unstage()
		return "\nwarning: profile/ not backed up: git commit: " + why(err)
	}
	if remotes, _ := git("remote"); len(remotes) == 0 {
		return ""
	}
	if _, err := git("-c", "push.autoSetupRemote=true", "push", "-q"); err != nil { // a remote added without -u still gets pushed
		return "\nwarning: profile/ committed but not pushed: " + why(err)
	}
	return ""
}
