package main

import (
	"bytes"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

// fakeWorld is a fresh profile folder and a clock stopped at 2026-01-15.
func fakeWorld(t *testing.T) world {
	return world{Profile: t.TempDir(), Now: func() time.Time { return time.Date(2026, 1, 15, 10, 0, 0, 0, time.UTC) }}
}

// bpe runs one command the way a user would and returns what it printed and its exit code.
func bpe(w world, args ...string) (string, int) {
	var out bytes.Buffer
	code := run(args, &out, w)
	return out.String(), code
}

func TestAddApplicationPrintsTheRow(t *testing.T) {
	w := fakeWorld(t)
	out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted", "cold")
	if want := "added: 2026-01-15 | Acme | SDE | Pune | https://jobs.example.com/1 | CV_Software | submitted | cold\n"; out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
}

func TestSecondApplyToTheSameRoleIsRefused(t *testing.T) {
	w := fakeWorld(t)
	bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted")
	out, code := bpe(w, "add", "applications", "acme", "QR", "Pune", "https://jobs.example.com/1", "CV_Quant", "submitted")
	if want := "already logged: acme https://jobs.example.com/1\n"; out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
	db, err := sql.Open("sqlite", filepath.Join(w.Profile, "bpe.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n int
	if err := db.QueryRow("SELECT count(*) FROM applications").Scan(&n); err != nil || n != 1 {
		t.Fatalf("applications rows = %d (%v), want 1", n, err)
	}
}

func TestUnknownStatusIsAnError(t *testing.T) {
	w := fakeWorld(t)
	out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/2", "CV_Software", "done")
	if !strings.HasPrefix(out, "error: ") || code != 1 {
		t.Fatalf("got %q (exit %d), want an error line (exit 1)", out, code)
	}
}

func TestMissingProfileFolderSaysWhereToRun(t *testing.T) {
	w := fakeWorld(t)
	w.Profile = filepath.Join(w.Profile, "profile")
	out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted")
	if want := "error: no profile/ folder here; run bpe from the project folder\n"; out != want || code != 1 {
		t.Fatalf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}

func TestCheckFailsOnAnUnformattedFile(t *testing.T) {
	w := fakeWorld(t)
	dir := t.TempDir() // a throwaway project folder
	w.Profile = filepath.Join(dir, "profile")
	for name, text := range map[string]string{"go.mod": "module x\n\ngo 1.22\n", "x.go": "package x\nfunc F(){}\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, code := bpe(w, "check")
	if !strings.Contains(out, "error: gofmt: x.go needs formatting\n") || code != 1 {
		t.Fatalf("got %q (exit %d), want a gofmt error naming x.go (exit 1)", out, code)
	}
}

func TestOnlyProgressAndClosedCarryANote(t *testing.T) {
	w := fakeWorld(t)
	for i, c := range []struct {
		status string
		ok     bool
	}{{"progress:told", true}, {"closed:rejected", true}, {"progress", false}, {"closed:", false}, {"offer:yay", false}, {"submitted:x", false}} {
		out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", fmt.Sprintf("https://jobs.example.com/%d", i), "CV_Software", c.status)
		if strings.HasPrefix(out, "added: ") != c.ok || (code == 0) != c.ok {
			t.Errorf("status %q: got %q (exit %d), want accepted=%v", c.status, out, code, c.ok)
		}
	}
}

// exampleWorld is fakeWorld with a copy of the committed example profile
// (Asha Rao, a made-up student) as its profile folder, inside a throwaway
// project folder holding one tiny Go package for check's Go checks.
func exampleWorld(t *testing.T) world {
	w := fakeWorld(t)
	dir := t.TempDir()
	w.Profile = filepath.Join(dir, "profile")
	if err := os.CopyFS(w.Profile, os.DirFS("../../example-profile")); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"go.mod": "module x\n\ngo 1.22\n", "x.go": "package x\n"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	w.Pdftotext = filepath.Join(t.TempDir(), "pdftotext") // a fake: "pdftotext -layout in out" writes "text of in"
	if err := os.WriteFile(w.Pdftotext, []byte("#!/bin/sh\necho \"text of $2\" > \"$3\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return w
}

// write puts text into a file under the profile folder.
func write(t *testing.T, w world, name, text string) {
	if err := os.WriteFile(filepath.Join(w.Profile, name), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGetPrintsOneField(t *testing.T) {
	w := exampleWorld(t)
	for field, want := range map[string]string{"name": "Asha Rao", "emails.offcampus": "asha.rao@example.com", "dob": "2004-03-14"} {
		if out, code := bpe(w, "get", field); out != want+"\n" || code != 0 {
			t.Errorf("get %s: got %q (exit %d), want %q (exit 0)", field, out, code, want)
		}
	}
}

func TestGetUnknownOrEmptyFieldIsAnError(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "details.toml", "name = \"\"\ncity = 'Pune' # home\n[emails]\noffcampus = \"a@example.com\"\n")
	for field, want := range map[string]string{
		"name":   "error: name is empty in details.toml\n",
		"pet":    "error: no field pet in details.toml\n",
		"emails": "error: no field emails in details.toml\n",
	} {
		if out, code := bpe(w, "get", field); out != want || code != 1 {
			t.Errorf("get %s: got %q (exit %d), want %q (exit 1)", field, out, code, want)
		}
	}
	if out, _ := bpe(w, "get", "city"); out != "Pune\n" {
		t.Errorf("get city: got %q, want %q", out, "Pune\n")
	}
}

func TestAnswerPrintsTheSingleBestSavedAnswer(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "answers.md", "# Saved answers\n\n- Notice period in days for an internship: 0\n- Notice period: Immediately\n- Relocation: Yes\n")
	if out, code := bpe(w, "answer", "Notice"); out != "- Notice period: Immediately\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want the closest wording (exit 0)", out, code)
	}
	if out, code := bpe(w, "answer", "pet name"); out != "error: no answer for pet name\n" || code != 1 {
		t.Fatalf("got %q (exit %d), want no answer (exit 1)", out, code)
	}
}

func TestAnswerAddSavesAndReplacesInThePlainFile(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "answers.md", "# Saved answers\n\n- Notice period: Immediately\n- Relocation: Yes")
	if out, code := bpe(w, "answer", "add", "Top projects", "1. A\n\n  2. B"); out != "answer: Top projects\n" || code != 0 {
		t.Fatalf("add: got %q (exit %d)", out, code)
	}
	if out, code := bpe(w, "answer", "add", "notice PERIOD", "Two weeks"); out != "answer: notice PERIOD\n" || code != 0 {
		t.Fatalf("replace: got %q (exit %d)", out, code)
	}
	b, _ := os.ReadFile(filepath.Join(w.Profile, "answers.md"))
	if want := "# Saved answers\n\n- notice PERIOD: Two weeks\n- Relocation: Yes\n- Top projects: 1. A 2. B\n"; string(b) != want {
		t.Fatalf("answers.md is %q, want %q", b, want)
	}
	if out, code := bpe(w, "answer", "add", "Notice: in days", "14"); out != "error: a question can't contain \": \"\n" || code != 1 {
		t.Fatalf("colon: got %q (exit %d)", out, code)
	}
}

func TestAnswerMapNeedsHalfCoverageAndPrefersTheClosestWording(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "answers.md", "- Notice period: Immediately\n- Notice period in days: 30\n- Do you have a valid passport: Yes\n")
	out, code := bpe(w, "answer-map", "What is your notice period?", "Notice period (days)", "Passport", "Days", "Current employer")
	want := `{"Current employer":null,"Days":null,"Notice period (days)":"30","Passport":"Yes","What is your notice period?":"Immediately"}` + "\n"
	if out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
}

func TestSetupExtractsEachCVBesideItsPDF(t *testing.T) {
	w := exampleWorld(t)
	out, code := bpe(w, "setup")
	if want := "extracted: cv/CV_Quant.txt\nextracted: cv/CV_Software.txt\n"; out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
	b, _ := os.ReadFile(filepath.Join(w.Profile, "cv", "CV_Quant.txt"))
	if want := "text of " + filepath.Join(w.Profile, "cv", "CV_Quant.pdf") + "\n"; string(b) != want {
		t.Fatalf("CV_Quant.txt is %q, want %q", b, want)
	}
}

func TestSetupWithoutPdftotextSaysHowToInstallIt(t *testing.T) {
	w := exampleWorld(t)
	w.Pdftotext = filepath.Join(t.TempDir(), "pdftotext")
	out, code := bpe(w, "setup")
	if want := noPdftotextLine + "\n"; out != want || code != 1 {
		t.Fatalf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}

func TestCheckPassesOnACopyOfTheExampleProfileAfterSetup(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	if out, code := bpe(w, "check"); out != "ok\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want ok (exit 0)", out, code)
	}
}

func TestCheckSaysWhatIsMissingFromTheSetup(t *testing.T) {
	for _, c := range []struct {
		name  string
		spoil func(t *testing.T, w *world)
		want  string
	}{
		{"no profile", func(t *testing.T, w *world) { os.RemoveAll(w.Profile) },
			"error: no profile/ folder; copy example-profile/ to profile/ and fill it in"},
		{"missing file", func(t *testing.T, w *world) { os.Remove(filepath.Join(w.Profile, "stories.md")) },
			"error: profile/stories.md is missing; copy it from example-profile/ and fill it in"},
		{"missing field", func(t *testing.T, w *world) { write(t, *w, "details.toml", "name = \"Asha Rao\"\n") },
			"error: details.toml: phone is missing"},
		{"unreadable details", func(t *testing.T, w *world) { write(t, *w, "details.toml", "name Asha Rao\n") },
			`error: details.toml line 1: want field = "value"`},
		{"unreadable details.toml", func(t *testing.T, w *world) { os.Chmod(filepath.Join(w.Profile, "details.toml"), 0) },
			"error: details.toml can't be read: open " + "PROFILE/details.toml: permission denied"},
		{"CV changed after setup", func(t *testing.T, w *world) {
			os.Chtimes(filepath.Join(w.Profile, "cv", "CV_Quant.txt"), time.Time{}, time.Now().Add(-time.Hour))
		}, "error: cv/CV_Quant.pdf changed since its text was extracted; run bpe setup"},
		{"unreadable answers.md", func(t *testing.T, w *world) { os.Chmod(filepath.Join(w.Profile, "answers.md"), 0) },
			"error: answers.md can't be read: open PROFILE/answers.md: permission denied"},
		{"empty secret", func(t *testing.T, w *world) {
			write(t, *w, "secrets.env", "MAIL_PASSWORD_OFFCAMPUS=x\nMAIL_PASSWORD_CAMPUS=\"\"\nMAIL_PASSWORD_PLACEMENT=x\n")
		}, "error: secrets.env: MAIL_PASSWORD_CAMPUS is empty"},
		{"empty field", func(t *testing.T, w *world) { write(t, *w, "details.toml", "roll = \"\"\n") },
			"error: details.toml: roll is empty"},
		{"no CVs", func(t *testing.T, w *world) { os.RemoveAll(filepath.Join(w.Profile, "cv")) },
			"error: no CV PDFs in profile/cv/"},
		{"CV without text", func(t *testing.T, w *world) { os.Remove(filepath.Join(w.Profile, "cv", "CV_Quant.txt")) },
			"error: cv/CV_Quant.pdf has no extracted text; run bpe setup"},
		{"secret in details.toml, not secrets.env", func(t *testing.T, w *world) {
			b, _ := os.ReadFile(filepath.Join(w.Profile, "details.toml"))
			write(t, *w, "details.toml", string(b)+"MAIL_PASSWORD_CAMPUS = \"example-app-password\"\n")
			write(t, *w, "secrets.env", "MAIL_PASSWORD_OFFCAMPUS=x\nMAIL_PASSWORD_PLACEMENT=x\n")
		}, "error: secrets.env: MAIL_PASSWORD_CAMPUS is missing"},
		{"missing mail rules", func(t *testing.T, w *world) { os.Remove(filepath.Join(w.Profile, "mail-rules.md")) },
			"error: profile/mail-rules.md is missing; copy it from example-profile/ and fill it in"},
		{"no mail_since", func(t *testing.T, w *world) {
			b, _ := os.ReadFile(filepath.Join(w.Profile, "details.toml"))
			write(t, *w, "details.toml", regexp.MustCompile(`(?m)^mail_since.*$`).ReplaceAllString(string(b), ""))
		}, "error: details.toml: mail_since is missing"},
		{"placement_day not a date", func(t *testing.T, w *world) {
			b, _ := os.ReadFile(filepath.Join(w.Profile, "details.toml"))
			write(t, *w, "details.toml", regexp.MustCompile(`(?m)^placement_day.*$`).ReplaceAllString(string(b), `placement_day = "1 Dec 2026"`))
		}, "error: details.toml: placement_day must be a date like 2026-12-01"},
		{"old firms.md section", func(t *testing.T, w *world) { write(t, *w, "firms.md", "## priority\n- Acme Labs: hires\n") },
			`error: firms.md line 1: unknown section "## priority"; want closed, B, special, aliases or last year`},
		{"no pdftotext", func(t *testing.T, w *world) { w.Pdftotext = filepath.Join(t.TempDir(), "pdftotext") }, noPdftotextLine},
	} {
		t.Run(c.name, func(t *testing.T) {
			if strings.HasPrefix(c.name, "unreadable ") && strings.Contains(c.want, "permission denied") && os.Geteuid() == 0 {
				t.Skip("root reads any file")
			}
			w := exampleWorld(t)
			bpe(w, "setup")
			c.spoil(t, &w)
			out, code := bpe(w, "check")
			c.want = strings.ReplaceAll(c.want, "PROFILE", w.Profile)
			if !strings.Contains("\n"+out, "\n"+c.want+"\n") || code != 1 {
				t.Fatalf("got %q (exit %d), want a line %q (exit 1)", out, code, c.want)
			}
		})
	}
}

const noPdftotextLine = "error: pdftotext is missing; install it with brew install poppler (macOS) or sudo apt install poppler-utils (Linux)"

func TestAnswerMapKeepsSymbolsReadable(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "answers.md", "- R&D experience: Yes, <1 year\n")
	if out, _ := bpe(w, "answer-map", "R&D experience"); out != `{"R&D experience":"Yes, <1 year"}`+"\n" {
		t.Fatalf("got %q", out)
	}
}

func TestAnswerAddWithoutItsArgumentsPrintsUsage(t *testing.T) {
	w := exampleWorld(t)
	if out, code := bpe(w, "answer", "add"); !strings.HasPrefix(out, "usage:") || code != 2 {
		t.Fatalf("got %q (exit %d), want usage (exit 2)", out, code)
	}
}

func TestDetailsAndSecretsTakeCommonHandEdits(t *testing.T) {
	w := exampleWorld(t)
	b, _ := os.ReadFile(filepath.Join(w.Profile, "details.toml"))
	write(t, w, "details.toml", strings.Replace(string(b), "[emails]", "[emails] # my three accounts", 1))
	bpe(w, "setup")
	write(t, w, "secrets.env", "export MAIL_PASSWORD_OFFCAMPUS='x'\nMAIL_PASSWORD_CAMPUS=\"x\"\nMAIL_PASSWORD_PLACEMENT=x\n")
	if out, _ := bpe(w, "get", "emails.campus"); out != "asha.rao@college.example.org\n" {
		t.Fatalf("get: got %q", out)
	}
	if out, code := bpe(w, "check"); out != "ok\n" || code != 0 {
		t.Fatalf("check: got %q (exit %d), want ok", out, code)
	}
}

func TestSetupTakesUpperCasePDFsAndSkipsOtherFiles(t *testing.T) {
	w := exampleWorld(t)
	cv := filepath.Join(w.Profile, "cv")
	os.Remove(filepath.Join(cv, "CV_Software.pdf"))
	os.Rename(filepath.Join(cv, "CV_Quant.pdf"), filepath.Join(cv, "CV_Quant.PDF"))
	os.WriteFile(filepath.Join(cv, "._CV_Quant.pdf"), []byte("macOS metadata"), 0o644)
	os.Mkdir(filepath.Join(cv, "old.pdf"), 0o755)
	os.Symlink(filepath.Join(cv, "CV_Quant.PDF"), filepath.Join(cv, "CV_Linked.pdf"))
	if out, _ := bpe(w, "setup"); out != "extracted: cv/CV_Linked.txt\nextracted: cv/CV_Quant.txt\n" {
		t.Fatalf("got %q", out)
	}
}

func TestFailedSetupLeavesNoOldTextBehind(t *testing.T) {
	w := exampleWorld(t)
	bpe(w, "setup")
	w.Pdftotext = "false"
	bpe(w, "setup")
	if _, err := os.Stat(filepath.Join(w.Profile, "cv", "CV_Quant.txt")); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("old CV text kept after a failed setup: %v", err)
	}
}

func TestAnswerAndAnswerAddEdgeCases(t *testing.T) {
	w := exampleWorld(t)
	if out, code := bpe(w, "answer", " "); out != "error: no answer for  \n" || code != 1 {
		t.Fatalf("empty topic: got %q (exit %d)", out, code)
	}
	path := filepath.Join(w.Profile, "answers.md")
	write(t, w, "answers.md", "")
	os.Chmod(path, 0o600)
	bpe(w, "answer", "add", "Q", "A")
	if b, _ := os.ReadFile(path); string(b) != "- Q: A\n" {
		t.Fatalf("answers.md is %q", b)
	}
	if fi, _ := os.Stat(path); fi.Mode().Perm() != 0o600 {
		t.Fatalf("answers.md mode is %v, want it kept at 0600", fi.Mode().Perm())
	}
	elsewhere := filepath.Join(t.TempDir(), "answers.md")
	os.Rename(path, elsewhere)
	os.Symlink(elsewhere, path)
	bpe(w, "answer", "add", "Q2", "B")
	if fi, _ := os.Lstat(path); fi.Mode()&fs.ModeSymlink == 0 {
		t.Fatalf("answers.md is no longer a symlink")
	}
	if b, _ := os.ReadFile(elsewhere); string(b) != "- Q: A\n- Q2: B\n" {
		t.Fatalf("linked answers.md is %q", b)
	}
	for _, qa := range [][2]string{{"", "x"}, {"Notice period", " \n"}} {
		if out, code := bpe(w, "answer", "add", qa[0], qa[1]); out != "error: a question and an answer are both needed\n" || code != 1 {
			t.Fatalf("add %q: got %q (exit %d)", qa, out, code)
		}
	}
}

func TestGetReadsDetailsSavedWithAByteOrderMark(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, "details.toml", "\ufeffname = \"Asha Rao\"\n")
	if out, _ := bpe(w, "get", "name"); out != "Asha Rao\n" {
		t.Fatalf("got %q", out)
	}
}

func TestGetSaysWhenDetailsCantBeRead(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	w := exampleWorld(t)
	os.Chmod(filepath.Join(w.Profile, "details.toml"), 0)
	if out, _ := bpe(w, "get", "name"); !strings.HasPrefix(out, "error: details.toml can't be read: ") {
		t.Fatalf("got %q", out)
	}
}

func TestSetupClearsStaleTextForAPDFDatedInTheFuture(t *testing.T) {
	w := exampleWorld(t)
	pdf := filepath.Join(w.Profile, "cv", "CV_Quant.pdf")
	os.Chtimes(pdf, time.Time{}, time.Now().Add(3*time.Hour)) // e.g. unzipped from a zone ahead
	bpe(w, "setup")
	if out, _ := bpe(w, "check"); strings.Contains(out, "changed since") {
		t.Fatalf("setup didn't clear the stale-text error: %q", out)
	}
}

// gitTree is fakeWorld inside a throwaway project folder that is a git
// repository tracking files, so check's guards have something to scan.
func gitTree(t *testing.T, files map[string]string) world {
	w := fakeWorld(t)
	dir := t.TempDir()
	w.Profile = filepath.Join(dir, "profile")
	for name, text := range files {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, dir, "init", "-q")
	gitIn(t, dir, "add", ".")
	return w
}

// gitIn runs git in dir and returns what it printed, failing the test if git fails.
func gitIn(t *testing.T, dir string, args ...string) string {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// The guard samples below are split across string concatenations so this
// file itself doesn't trip the guards it tests.
func TestCheckFailsOnAnAbsoluteHomePath(t *testing.T) {
	for _, line := range []string{"see /Users" + "/jane/apply", "cd /home" + "/jane/x", "dir, _ := os.User" + "HomeDir()", "cat $" + "HOME/notes", "cp cv.pdf ~" + "/Desktop",
		"dir := \"/Users" + "/jane\"", "cd /home" + "/jane", "os.Getenv(\"HOM" + "E\")", "u.Home" + "Dir + \"/cv\"", "C:\\Users" + "\\jane\\cv.pdf",
		"c:/users" + "/jane/cv.pdf", "copy %USER" + "PROFILE%\\cv", "$env:USER" + "PROFILE"} {
		w := gitTree(t, map[string]string{"notes.md": "first line\n" + line + "\n"})
		out, code := bpe(w, "check")
		if !strings.Contains(out, "error: notes.md:2: absolute home path\n") || code != 1 {
			t.Errorf("%q: got %q (exit %d), want a line naming notes.md:2 (exit 1)", line, out, code)
		}
	}
}

func TestCheckFailsOnARealEmailAddress(t *testing.T) {
	w := gitTree(t, map[string]string{
		"notes.md": "write to jane.doe" + "@gmail.com\nor Jane.Doe" + "@Mail.Acme.co.in\n" +
			"fakes: asha@example.com, hr@jobs.example.org, a@example.net, b@campus.test, c@nowhere.invalid\n",
		"example-profile/details.toml": "email = \"asha.rao" + "@gmail.com\"\n",
	})
	out, code := bpe(w, "check")
	for _, want := range []string{"error: notes.md:1: real email address\n", "error: notes.md:2: real email address\n"} {
		if !strings.Contains(out, want) || code != 1 {
			t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
		}
	}
	if strings.Contains(out, "notes.md:3:") || strings.Contains(out, "details.toml") {
		t.Errorf("flagged a fake domain or the example profile: %q", out)
	}
}

func TestCheckTakesALookalikeFakeDomainAsReal(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "jane" + "@notexample.com\n"})
	if out, _ := bpe(w, "check"); !strings.Contains(out, "error: notes.md:1: real email address\n") {
		t.Errorf("got %q, want notes.md:1 flagged", out)
	}
}

func TestCheckFailsOnAPhoneNumber(t *testing.T) {
	phones := []string{"call +91 98765 " + "43210", "mobile: 98765" + "43210", "US (555) 123-" + "4567", "+1 555-123-" + "4567"}
	w := gitTree(t, map[string]string{
		"notes.md":                     strings.Join(phones, "\n") + "\ndated 2026-12-01, order 1234567890123, v1.64.0, 12:30\n",
		"example-profile/details.toml": "phone = \"+91 98765 " + "43210\"\n",
	})
	out, code := bpe(w, "check")
	for i := range phones {
		if want := fmt.Sprintf("error: notes.md:%d: phone number\n", i+1); !strings.Contains(out, want) || code != 1 {
			t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
		}
	}
	if strings.Contains(out, "notes.md:5:") || strings.Contains(out, "details.toml") {
		t.Errorf("flagged a non-phone or the example profile: %q", out)
	}
}

func TestCheckFailsOnSQLOutsideTheStore(t *testing.T) {
	w := gitTree(t, map[string]string{
		"store/store.go":     "package store\n\nimport (\n\t\"database/sql\"\n\n\t_ \"modernc.org/sqlite\"\n)\n\nfunc Add(db *sql.DB) { db.Exec(\"INSERT\") }\n",
		"app/imports.go":     "package app\n\nimport \"database/sql\"\n\nvar _ sql.DB\n",
		"store/migrate/m.go": "package migrate\n\nimport \"database/sql\"\n\nvar _ sql.DB\n",
		"app/driver.go":      "package app\n\nimport _ \"modernc.org/sqlite\"\n",
		"app/runs.go":        "package app\n\nfunc F(db interface{ QueryRow(string) any }) {\n\tdb.QueryRow(\"SELECT 1\")\n}\n",
		"app/clean.go":       "package app\n\nimport (\n\t\"net/url\"\n\t\"os/exec\"\n)\n\nfunc G(u *url.URL) { exec.Command(\"ls\").Run(); u.Query() }\n",
		"app/app_test.go":    "package app\n\nimport \"database/sql\"\n\nvar _ sql.DB\n", // a test may check what landed
	})
	out, code := bpe(w, "check")
	for _, want := range []string{"app/imports.go:3", "app/driver.go:3", "app/runs.go:4"} {
		if want = "error: " + want + ": SQL outside the store\n"; !strings.Contains(out, want) || code != 1 {
			t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
		}
	}
	if strings.Contains(out, "store/") || strings.Contains(out, "clean.go") || strings.Contains(out, "app_test.go") {
		t.Errorf("flagged the store, a clean file or a test: %q", out)
	}
}

func TestCheckReportsEachGuardAndSparesACleanFile(t *testing.T) {
	w := gitTree(t, map[string]string{
		"home.md":      "notes in /Users" + "/jane/apply\n",
		"email.md":     "jane" + "@gmail.com\n",
		"phone.md":     "+91 98765 " + "43210\n",
		"app/db.go":    "package app\n\nimport \"database/sql\"\n\nvar _ sql.DB\n",
		"app/clean.go": "package app\n\n// Mail goes to asha@example.com, never to a real inbox.\nconst Mail = \"asha@example.com\"\n",
	})
	out, code := bpe(w, "check")
	want := []string{
		"error: home.md:1: absolute home path",
		"error: email.md:1: real email address",
		"error: phone.md:1: phone number",
		"error: app/db.go:3: SQL outside the store",
	}
	for _, line := range want {
		if !strings.Contains(out, line+"\n") || code != 1 {
			t.Errorf("missing %q in %q (exit %d, want 1)", line, out, code)
		}
	}
	if strings.Contains(out, "clean.go") {
		t.Errorf("flagged the clean file: %q", out)
	}
}

func TestCheckSaysSoWhenGitCantListTheFiles(t *testing.T) {
	w := fakeWorld(t)
	dir := t.TempDir()
	w.Profile = filepath.Join(dir, "profile")
	if err := os.WriteFile(filepath.Join(dir, ".git"), []byte("not a gitdir\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, code := bpe(w, "check"); !strings.Contains(out, "error: guards: git ls-files: ") || code != 1 {
		t.Fatalf("got %q (exit %d), want an error line saying the guards couldn't run (exit 1)", out, code)
	}
}

func TestCheckSparesIDsAndTimestampsThatLookLikePhones(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "https://jobs.example.com/view/3912345678/\nt := time.Unix(1700000000, 0)\nts: 1733011200\n"})
	if out, _ := bpe(w, "check"); strings.Contains(out, "phone number") {
		t.Errorf("flagged an ID or a timestamp: %q", out)
	}
}

func TestCheckSparesPDFCrossReferenceLines(t *testing.T) {
	w := gitTree(t, map[string]string{"testdata/cv.pdf": "%PDF-1.4\n\x00\x01\x02\n0000000015 00000 n\n"})
	if out, _ := bpe(w, "check"); strings.Contains(out, "cv.pdf") {
		t.Errorf("flagged an xref line: %q", out)
	}
}

func TestCheckSparesSSHGitRemotes(t *testing.T) {
	w := gitTree(t, map[string]string{"README.md": "git clone git" + "@github.com:someone/bpe.git\n"})
	if out, _ := bpe(w, "check"); strings.Contains(out, "real email address") {
		t.Errorf("flagged a git remote: %q", out)
	}
}

func TestCheckSparesHomeSegmentsInURLs(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "see https://docs.example.com/home/intro/ and https://example.com/Users/list/\n"})
	if out, _ := bpe(w, "check"); strings.Contains(out, "absolute home path") {
		t.Errorf("flagged a URL: %q", out)
	}
}

func TestCheckFailsOnAnAddressFollowedByAColon(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "write to jane" + "@gmail.com: she replies fast\n"})
	if out, _ := bpe(w, "check"); !strings.Contains(out, "error: notes.md:1: real email address\n") {
		t.Errorf("got %q, want notes.md:1 flagged", out)
	}
}

func TestCheckSkipsBinaryFiles(t *testing.T) {
	w := gitTree(t, map[string]string{"logo.png": "\x89PNG\x00\x01\x1a~" + "/\xff\n"})
	if out, _ := bpe(w, "check"); strings.Contains(out, "logo.png") {
		t.Errorf("flagged a binary file: %q", out)
	}
}

func TestCheckScansNewFilesButNotIgnoredOnes(t *testing.T) {
	w := gitTree(t, map[string]string{".gitignore": "profile/\n"})
	dir := filepath.Dir(w.Profile)
	for name, text := range map[string]string{"new.md": "jane" + "@gmail.com\n", "profile/details.toml": "email = \"jane" + "@gmail.com\"\n"} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, _ := bpe(w, "check")
	if !strings.Contains(out, "error: new.md:1: real email address\n") || strings.Contains(out, "profile/details.toml:") {
		t.Errorf("got %q, want new.md flagged and the ignored profile spared", out)
	}
}

func TestCheckFailsOnADottedPhoneNumber(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "call 555.123." + "4567\n"})
	if out, _ := bpe(w, "check"); !strings.Contains(out, "error: notes.md:1: phone number\n") {
		t.Errorf("got %q, want notes.md:1 flagged", out)
	}
}

func TestCheckFailsOnASymlinkIntoAHomeFolder(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "clean\n"})
	if err := os.Symlink("/Users"+"/jane/cv.pdf", filepath.Join(filepath.Dir(w.Profile), "cv.pdf")); err != nil {
		t.Fatal(err)
	}
	if out, _ := bpe(w, "check"); !strings.Contains(out, "error: cv.pdf:1: absolute home path\n") {
		t.Errorf("got %q, want the link's target flagged", out)
	}
}

func TestCheckSaysSoWhenItCantReadAFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	w := gitTree(t, map[string]string{"notes.md": "clean\n"})
	if err := os.Chmod(filepath.Join(filepath.Dir(w.Profile), "notes.md"), 0); err != nil {
		t.Fatal(err)
	}
	if out, code := bpe(w, "check"); !strings.Contains(out, "error: notes.md: ") || code != 1 {
		t.Errorf("got %q (exit %d), want an error naming notes.md (exit 1)", out, code)
	}
}

func TestCheckSparesRangesAndDecimalsButNotE164(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "stipend 50000-80000\nports 30000 32767\nx = 7000000000.0\ntel:+1555123" + "4567\n"})
	out, _ := bpe(w, "check")
	if strings.Contains(out, "notes.md:1:") || strings.Contains(out, "notes.md:2:") || strings.Contains(out, "notes.md:3:") {
		t.Errorf("flagged a range, a port pair or a decimal: %q", out)
	}
	if !strings.Contains(out, "error: notes.md:4: phone number\n") {
		t.Errorf("got %q, want the E.164 number on line 4 flagged", out)
	}
}

func TestCheckTellsAddressesFromRemotesAndAssets(t *testing.T) {
	w := gitTree(t, map[string]string{"notes.md": "git clone ssh://git" + "@github.com/o/r.git\n![logo](img/logo" + "@2x.png)\nhr" + "@acme.in:Ravi\n"})
	out, _ := bpe(w, "check")
	if strings.Contains(out, "notes.md:1:") || strings.Contains(out, "notes.md:2:") {
		t.Errorf("flagged a remote or an image name: %q", out)
	}
	if !strings.Contains(out, "error: notes.md:3: real email address\n") {
		t.Errorf("got %q, want line 3 flagged", out)
	}
}

// profileRepo is exampleWorld whose profile folder is its own git
// repository with everything committed, and git runs git there.
func profileRepo(t *testing.T) (world, func(args ...string) string) {
	w := exampleWorld(t)
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull) // the developer's own hooks and signing stay out
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) string { return gitIn(t, w.Profile, args...) }
	git("init", "-q")
	git("config", "user.name", "Asha Rao")
	git("config", "user.email", "asha@example.com")
	git("add", ".")
	git("commit", "-q", "-m", "Start profile")
	return w, git
}

func TestAWriteCommitsOnlyTheFilesItChanged(t *testing.T) {
	w, git := profileRepo(t)
	write(t, w, "stories.md", "a story still being written\n")
	if out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted"); code != 0 {
		t.Fatalf("add: got %q (exit %d)", out, code)
	}
	if n := git("rev-list", "--count", "HEAD"); n != "2" {
		t.Fatalf("commits = %s, want 2", n)
	}
	if files := git("show", "--name-only", "--format=", "HEAD"); files != "bpe.db" {
		t.Fatalf("last commit has %q, want only bpe.db", files)
	}
	if msg := git("log", "-1", "--format=%B"); msg != "Log application: Acme" {
		t.Fatalf("message = %q, want %q", msg, "Log application: Acme")
	}
	if dirty := git("status", "--porcelain"); dirty != "M stories.md" {
		t.Fatalf("status = %q, want stories.md left uncommitted", dirty)
	}
}

func TestAnswerAddAndSetupCommitWhatTheyWrote(t *testing.T) {
	w, git := profileRepo(t)
	for _, c := range []struct {
		args           []string
		files, subject string
	}{
		{[]string{"answer", "add", "Notice period", "Two weeks"}, "answers.md", "Save answer: Notice period"},
		{[]string{"setup"}, "cv/CV_Quant.txt\ncv/CV_Software.txt", "Extract CV text"},
	} {
		if out, code := bpe(w, c.args...); code != 0 {
			t.Fatalf("%v: got %q (exit %d)", c.args, out, code)
		}
		if files := git("show", "--name-only", "--format=", "HEAD"); files != c.files {
			t.Fatalf("%v: last commit has %q, want %q", c.args, files, c.files)
		}
		if msg := git("log", "-1", "--format=%B"); msg != c.subject {
			t.Fatalf("%v: message = %q, want %q", c.args, msg, c.subject)
		}
	}
	if out, _ := bpe(w, "setup"); git("rev-list", "--count", "HEAD") != "3" {
		t.Fatalf("an unchanged setup (%q) committed again", out)
	}
}

func TestALongCommitSubjectIsCutTo50Characters(t *testing.T) {
	w, git := profileRepo(t)
	firm := "Zürich Quantitative Research and Trading Partners LLP"
	bpe(w, "add", "applications", firm, "QR", "Zürich", "https://jobs.example.com/9", "CV_Quant", "submitted")
	if msg, want := git("log", "-1", "--format=%B"), "Log application: Zürich Quantitative Research and"; msg != want {
		t.Fatalf("message = %q, want %q", msg, want)
	}
	bpe(w, "answer", "add", "Why\n  this role", "Because")
	if msg, want := git("log", "-1", "--format=%B"), "Save answer: Why this role"; msg != want {
		t.Fatalf("message = %q, want %q", msg, want)
	}
}

func TestAWritePushesToTheProfileRemote(t *testing.T) {
	w, git := profileRepo(t)
	remote := filepath.Join(t.TempDir(), "profile.git")
	gitIn(t, t.TempDir(), "init", "-q", "--bare", remote)
	git("remote", "add", "origin", remote) // no upstream set: bpe's first push sets it
	if out, code := bpe(w, "answer", "add", "Notice period", "Two weeks"); out != "answer: Notice period\n" || code != 0 {
		t.Fatalf("got %q (exit %d)", out, code)
	}
	if pushed := git("--git-dir", remote, "log", "-1", "--format=%s"); pushed != "Save answer: Notice period" {
		t.Fatalf("remote's last commit is %q, want the new answer", pushed)
	}
}

func TestAFailedPushOrCommitWarnsButTheWriteStands(t *testing.T) {
	w, git := profileRepo(t)
	git("remote", "add", "origin", filepath.Join(t.TempDir(), "gone.git"))
	out, code := bpe(w, "answer", "add", "Notice period", "Two weeks")
	if lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n"); len(lines) != 2 || lines[0] != "answer: Notice period" ||
		!strings.HasPrefix(lines[1], "warning: profile/ committed but not pushed: ") || code != 0 {
		t.Fatalf("got %q (exit %d), want the answer and one push warning (exit 0)", out, code)
	}
	if msg := git("log", "-1", "--format=%s"); msg != "Save answer: Notice period" {
		t.Fatalf("last commit is %q, want the new answer", msg)
	}
	hooks := t.TempDir() // a pre-commit hook that refuses every commit
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	git("config", "core.hooksPath", hooks)
	out, code = bpe(w, "answer", "add", "Relocation", "Yes")
	if want := "answer: Relocation\nwarning: profile/ not backed up: git commit: exit status 1\n"; out != want || code != 0 {
		t.Fatalf("got %q (exit %d), want %q (exit 0)", out, code, want)
	}
	if b, _ := os.ReadFile(filepath.Join(w.Profile, "answers.md")); !strings.Contains(string(b), "- Relocation: Yes") {
		t.Fatalf("answers.md lost the answer: %q", b)
	}
	if staged := git("diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("a refused commit left %q staged, want the index as it was", staged)
	}
}

func TestWithoutAProfileRepoNothingIsCommittedOrSaid(t *testing.T) {
	w := exampleWorld(t)
	project := filepath.Dir(w.Profile) // the project folder is a repository, but profile/ is not its own
	gitIn(t, project, "init", "-q")
	if out, code := bpe(w, "answer", "add", "Notice period", "Two weeks"); out != "answer: Notice period\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want only the answer line (exit 0)", out, code)
	}
	if out := gitIn(t, project, "rev-list", "--all"); out != "" {
		t.Fatalf("project repository has commits %q, want none", out)
	}
	if out := gitIn(t, project, "diff", "--cached", "--name-only"); out != "" {
		t.Fatalf("project repository has staged %q, want nothing", out)
	}
}

func TestAFailedWriteCommitsNothing(t *testing.T) {
	w, git := profileRepo(t)
	if out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/2", "CV_Software", "done"); code != 1 {
		t.Fatalf("got %q (exit %d), want an error (exit 1)", out, code)
	}
	if n := git("rev-list", "--count", "HEAD"); n != "1" {
		t.Fatalf("commits = %s, want only the first: a refused application backs nothing up", n)
	}
}

func TestASymlinkedAnswersFileCommitsItsTarget(t *testing.T) {
	for _, absolute := range []bool{false, true} {
		t.Run(fmt.Sprint("absolute link: ", absolute), func(t *testing.T) {
			w, git := profileRepo(t)
			notes := filepath.Join(w.Profile, "notes", "answers.md")
			if err := os.Mkdir(filepath.Dir(notes), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(filepath.Join(w.Profile, "answers.md"), notes); err != nil {
				t.Fatal(err)
			}
			target := filepath.Join("notes", "answers.md")
			if absolute {
				target = notes
			}
			if err := os.Symlink(target, filepath.Join(w.Profile, "answers.md")); err != nil {
				t.Fatal(err)
			}
			git("add", "-A")
			git("commit", "-q", "-m", "Move answers into notes")
			if absolute { // under a relative profile, as when run from the project folder
				t.Chdir(filepath.Dir(w.Profile))
				w.Profile = "profile"
			}
			if out, code := bpe(w, "answer", "add", "Notice period", "Two weeks"); out != "answer: Notice period\n" || code != 0 {
				t.Fatalf("got %q (exit %d)", out, code)
			}
			if files := git("show", "--name-only", "--format=", "HEAD"); files != "notes/answers.md" {
				t.Fatalf("last commit has %q, want notes/answers.md", files)
			}
		})
	}
}

func TestABrokenProfileRepoWarns(t *testing.T) {
	w := exampleWorld(t)
	write(t, w, ".git", "not a repository\n")
	out, code := bpe(w, "answer", "add", "Notice period", "Two weeks")
	if lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n"); len(lines) != 2 || lines[0] != "answer: Notice period" ||
		!strings.HasPrefix(lines[1], "warning: profile/ not backed up: ") || code != 0 {
		t.Fatalf("got %q (exit %d), want the answer and one warning (exit 0)", out, code)
	}
}

func TestABackupIgnoresAnInheritedGitDir(t *testing.T) {
	w, git := profileRepo(t)
	project := filepath.Dir(w.Profile) // say bpe runs from a hook in the project's own repository
	gitIn(t, project, "init", "-q")
	t.Setenv("GIT_DIR", filepath.Join(project, ".git"))
	t.Setenv("GIT_WORK_TREE", project)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(project, ".git", "index"))
	bpe(w, "answer", "add", "Notice period", "Two weeks")
	for _, v := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		os.Unsetenv(v)
	}
	if msg := git("log", "-1", "--format=%s"); msg != "Save answer: Notice period" {
		t.Fatalf("profile's last commit is %q, want the new answer", msg)
	}
	if out := gitIn(t, project, "diff", "--cached", "--name-only"); out != "" {
		t.Fatalf("project repository has staged %q, want nothing", out)
	}
}

func TestABackupTakesFileNamesLiterally(t *testing.T) {
	w, git := profileRepo(t)
	write(t, w, "cv/CV_Quant1.txt", "notes kept by hand\n")
	git("add", "cv/CV_Quant1.txt")
	git("commit", "-q", "-m", "Add notes")
	write(t, w, "cv/CV_Quant1.txt", "notes still being edited\n")
	for _, name := range []string{"CV_Quant", "CV_Software"} {
		if err := os.Rename(filepath.Join(w.Profile, "cv", name+".pdf"), filepath.Join(w.Profile, "cv", name+"[1].pdf")); err != nil {
			t.Fatal(err)
		}
	}
	if out, code := bpe(w, "setup"); code != 0 {
		t.Fatalf("setup: got %q (exit %d)", out, code)
	}
	if files := git("show", "--name-only", "--format=", "HEAD"); files != "cv/CV_Quant[1].txt\ncv/CV_Software[1].txt" {
		t.Fatalf("last commit has %q, want only the extracted text", files)
	}
}

func TestAFileGitWontAddWarns(t *testing.T) {
	w, git := profileRepo(t)
	write(t, w, ".gitignore", "bpe.db\n")
	git("add", ".gitignore")
	git("commit", "-q", "-m", "Ignore the database")
	out, code := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted")
	if lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n"); len(lines) != 2 || !strings.HasPrefix(lines[0], "added: ") ||
		!strings.HasPrefix(lines[1], "warning: profile/ not backed up: git add: ") || code != 0 {
		t.Fatalf("got %q (exit %d), want the row and one warning (exit 0)", out, code)
	}
}

func TestAnEmptyProfileGitDirNeverReachesAParentRepo(t *testing.T) {
	w := exampleWorld(t)
	project := filepath.Dir(w.Profile) // a repository above profile/ that doesn't ignore it
	gitIn(t, project, "init", "-q")
	if err := os.Mkdir(filepath.Join(w.Profile, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	out, _ := bpe(w, "answer", "add", "Notice period", "Two weeks")
	if staged := gitIn(t, project, "diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("parent repository has %q staged (output %q), want nothing", staged, out)
	}
}

func TestAFailedAddLeavesNothingStaged(t *testing.T) {
	w, git := profileRepo(t)
	write(t, w, ".gitignore", "cv/CV_Software.txt\n")
	git("add", ".gitignore")
	git("commit", "-q", "-m", "Ignore one CV's text")
	out, _ := bpe(w, "setup")
	if !strings.Contains(out, "\nwarning: profile/ not backed up: git add: ") {
		t.Fatalf("got %q, want a git add warning", out)
	}
	if staged := git("diff", "--cached", "--name-only"); staged != "" {
		t.Fatalf("a failed backup left %q staged, want the index as it was", staged)
	}
}

func TestACVFolderLinkedOutsideTheProfileIsLeftOut(t *testing.T) {
	w, git := profileRepo(t)
	synced := filepath.Join(t.TempDir(), "cv") // say a synced folder elsewhere
	if err := os.Rename(filepath.Join(w.Profile, "cv"), synced); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(synced, filepath.Join(w.Profile, "cv")); err != nil {
		t.Fatal(err)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "Link the CV folder")
	if out, code := bpe(w, "setup"); out != "extracted: cv/CV_Quant.txt\nextracted: cv/CV_Software.txt\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want only the extracted lines (exit 0)", out, code)
	}
	if n := git("rev-list", "--count", "HEAD"); n != "2" {
		t.Fatalf("commits = %s, want no new one: the text lives outside profile/", n)
	}
}

func TestTheStudentsHooksStillReadGlobs(t *testing.T) {
	w, git := profileRepo(t)
	hooks := t.TempDir() // a pre-commit hook that refuses any database
	hook := "#!/bin/sh\n[ -z \"$(git diff --cached --name-only -- '*.db')\" ]\n"
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte(hook), 0o755); err != nil {
		t.Fatal(err)
	}
	git("config", "core.hooksPath", hooks)
	out, _ := bpe(w, "add", "applications", "Acme", "SDE", "Pune", "https://jobs.example.com/1", "CV_Software", "submitted")
	if !strings.HasSuffix(out, "\nwarning: profile/ not backed up: git commit: exit status 1\n") {
		t.Fatalf("got %q, want the hook to refuse the commit", out)
	}
}

func TestARejectedPushSaysWhy(t *testing.T) {
	w, git := profileRepo(t)
	remote := filepath.Join(t.TempDir(), "profile.git")
	gitIn(t, filepath.Dir(remote), "init", "-q", "--bare", remote)
	git("remote", "add", "origin", remote)
	git("push", "-q", "-u", "origin", "HEAD")
	other := filepath.Join(t.TempDir(), "laptop") // the same profile, pushed from another machine
	gitIn(t, filepath.Dir(other), "clone", "-q", remote, other)
	gitIn(t, other, "-c", "user.name=Asha Rao", "-c", "user.email=asha@example.com", "commit", "-q", "--allow-empty", "-m", "From the laptop")
	gitIn(t, other, "push", "-q")
	out, _ := bpe(w, "answer", "add", "Notice period", "Two weeks")
	if !strings.Contains(out, "\nwarning: profile/ committed but not pushed: ! [rejected]") {
		t.Fatalf("got %q, want the push's rejection in the warning", out)
	}
}

func TestTextRemovedUnderALinkedCVFolderIsCommitted(t *testing.T) {
	w, git := profileRepo(t)
	if err := os.Rename(filepath.Join(w.Profile, "cv"), filepath.Join(w.Profile, "cvs")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("cvs", filepath.Join(w.Profile, "cv")); err != nil {
		t.Fatal(err)
	}
	if out, code := bpe(w, "setup"); code != 0 {
		t.Fatalf("setup: got %q (exit %d)", out, code)
	}
	git("add", "-A")
	git("commit", "-q", "-m", "Link the CV folder")
	w.Pdftotext = "false" // every extraction fails, so setup removes the old text
	if out, code := bpe(w, "setup"); strings.Contains(out, "warning") || code != 1 {
		t.Fatalf("setup: got %q (exit %d), want extraction errors and no warning (exit 1)", out, code)
	}
	if files := git("show", "--name-only", "--format=", "HEAD"); files != "cvs/CV_Quant.txt\ncvs/CV_Software.txt" {
		t.Fatalf("last commit has %q, want both removed texts", files)
	}
}

func TestAFailedAddOfARemovedFileWarns(t *testing.T) {
	w, _ := profileRepo(t)
	if out, code := bpe(w, "setup"); code != 0 { // commits the text it extracts
		t.Fatalf("setup: got %q (exit %d)", out, code)
	}
	write(t, w, ".git/index.lock", "") // say a git app is busy with the index
	w.Pdftotext = "false"              // every extraction fails, so setup removes the old text
	if out, _ := bpe(w, "setup"); !strings.Contains(out, "\nwarning: profile/ not backed up: git add: ") {
		t.Fatalf("got %q, want a git add warning", out)
	}
}

func TestABackupIgnoresConfigFromAnOuterGitCommand(t *testing.T) {
	w, git := profileRepo(t)
	hooks := t.TempDir() // the outer repository's hooks, which refuse every commit
	if err := os.WriteFile(filepath.Join(hooks, "pre-commit"), []byte("#!/bin/sh\nexit 1\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_PARAMETERS", "'core.hookspath'='"+hooks+"'") // as `git -c core.hooksPath=... commit` passes to a hook running bpe
	t.Setenv("GIT_CONFIG_COUNT", "1")
	t.Setenv("GIT_CONFIG_KEY_0", "core.hooksPath")
	t.Setenv("GIT_CONFIG_VALUE_0", hooks)
	if out, code := bpe(w, "answer", "add", "Notice period", "Two weeks"); out != "answer: Notice period\n" || code != 0 {
		t.Fatalf("got %q (exit %d), want the answer backed up quietly", out, code)
	}
	os.Unsetenv("GIT_CONFIG_PARAMETERS")
	os.Unsetenv("GIT_CONFIG_COUNT")
	if n := git("rev-list", "--count", "HEAD"); n != "2" {
		t.Fatalf("commits = %s, want 2", n)
	}
}
