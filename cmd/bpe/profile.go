package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// readProfileFile reads one file of the profile, saying plainly when it
// is missing or can't be read.
func readProfileFile(profile, name string) ([]byte, error) {
	b, err := os.ReadFile(filepath.Join(profile, name))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errors.New("profile/" + name + " is missing; copy it from example-profile/ and fill it in")
	}
	if err != nil {
		return nil, fmt.Errorf("%s can't be read: %w", name, err)
	}
	return b, nil
}

// details reads profile/details.toml into a map from field to value, where
// a field under [section] is "section.field".
// ponytail: a TOML subset (key = "string", key = 'literal', bare values,
// [section], # comments); add arrays or multi-line strings when a field needs one.
func details(profile string) (map[string]string, error) {
	b, err := readProfileFile(profile, "details.toml")
	if err != nil {
		return nil, err
	}
	m, section := map[string]string{}, ""
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") { // a BOM from Notepad
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if h, _, _ := strings.Cut(line, "#"); strings.HasPrefix(h, "[") && strings.HasSuffix(strings.TrimSpace(h), "]") {
			h = strings.TrimSpace(h)
			section = strings.TrimSpace(h[1:len(h)-1]) + "."
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		v, ok2 := tomlValue(strings.TrimSpace(val))
		if !ok || !ok2 {
			return nil, fmt.Errorf("details.toml line %d: want field = \"value\"", i+1)
		}
		m[section+strings.TrimSpace(key)] = v
	}
	return m, nil
}

// zone is the student's time zone from details.toml. An empty one is an
// error, as time.LoadLocation would quietly take it for UTC.
func zone(d map[string]string) (*time.Location, error) {
	loc, err := time.LoadLocation(d["timezone"])
	if err != nil || d["timezone"] == "" {
		return nil, errors.New("details.toml: timezone must be a zone like Asia/Kolkata")
	}
	return loc, nil
}

// tomlValue reads one value and an optional trailing # comment.
func tomlValue(s string) (string, bool) {
	var v, rest string
	switch {
	case strings.HasPrefix(s, `"`):
		q, err := strconv.QuotedPrefix(s)
		if err != nil {
			return "", false
		}
		v, _ = strconv.Unquote(q)
		rest = s[len(q):]
	case strings.HasPrefix(s, "'"):
		end := strings.IndexByte(s[1:], '\'')
		if end < 0 {
			return "", false
		}
		v, rest = s[1:end+1], s[end+2:]
	default:
		v, _, _ = strings.Cut(s, "#")
		return strings.TrimSpace(v), true
	}
	rest = strings.TrimSpace(rest)
	return v, rest == "" || rest[0] == '#'
}

// get prints one field from details.toml.
func get(profile, field string) string {
	d, err := details(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	v, ok := d[field]
	if !ok {
		return "error: no field " + field + " in details.toml"
	}
	if v == "" {
		return "error: " + field + " is empty in details.toml"
	}
	return v
}

// saved is one line of answers.md: "- <question>: <answer>".
type saved struct{ question, answer string }

// parseAnswer reads one line of answers.md. Lines that don't start with
// "- " (headings, comments) are not answers.
func parseAnswer(line string) (saved, bool) {
	q, a, ok := strings.Cut(strings.TrimPrefix(line, "- "), ": ")
	return saved{q, strings.TrimSpace(a)}, ok && strings.HasPrefix(line, "- ")
}

// answers reads every saved answer from profile/answers.md.
func answers(profile string) ([]saved, error) {
	b, err := readProfileFile(profile, "answers.md")
	if err != nil {
		return nil, err
	}
	var s []saved
	for _, line := range strings.Split(string(b), "\n") {
		if x, ok := parseAnswer(line); ok {
			s = append(s, x)
		}
	}
	return s, nil
}

// answer prints the saved answer whose question contains the topic, the
// shortest such question winning as the closest wording.
func answer(profile, topic string) string {
	s, err := answers(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	best, t := -1, strings.ToLower(strings.TrimSpace(topic))
	for i, x := range s {
		if t != "" && strings.Contains(strings.ToLower(x.question), t) && (best < 0 || len(x.question) < len(s[best].question)) {
			best = i
		}
	}
	if best < 0 {
		return "error: no answer for " + topic
	}
	return "- " + s[best].question + ": " + s[best].answer
}

var newlines = regexp.MustCompile(`\s*\n\s*`)

// addAnswer saves an answer to answers.md on one line, replacing the line
// of an existing answer to the same question (ignoring case) in place.
func addAnswer(profile, question, ans string) string {
	q, a := strings.TrimSpace(newlines.ReplaceAllString(question, " ")), strings.TrimSpace(newlines.ReplaceAllString(ans, " "))
	if q == "" || a == "" {
		return "error: a question and an answer are both needed"
	}
	if strings.Contains(q, ": ") {
		return `error: a question can't contain ": "`
	}
	b, err := readProfileFile(profile, "answers.md")
	if err != nil {
		return "error: " + err.Error()
	}
	path := filepath.Join(profile, "answers.md")
	if target, err := filepath.EvalSymlinks(path); err == nil {
		path = target // keep a symlinked answers.md a symlink
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "error: " + err.Error()
	}
	var lines []string
	if text := strings.TrimSuffix(string(b), "\n"); text != "" {
		lines = strings.Split(text, "\n")
	}
	line := "- " + q + ": " + a
	i := slices.IndexFunc(lines, func(l string) bool {
		old, ok := parseAnswer(l)
		return ok && strings.EqualFold(old.question, q)
	})
	if i < 0 {
		lines = append(lines, line)
	} else {
		lines[i] = line
	}
	// Write a copy, then swap it in, so a crash mid-write can't empty the file.
	if err := os.WriteFile(path+".tmp", []byte(strings.Join(lines, "\n")+"\n"), fi.Mode().Perm()); err != nil {
		return "error: " + err.Error()
	}
	if err := os.Rename(path+".tmp", path); err != nil {
		return "error: " + err.Error()
	}
	return "answer: " + q + backup(profile, "Save answer: "+q, "answers.md")
}

var (
	wordRE    = regexp.MustCompile(`[a-z0-9]+`)
	stopwords = map[string]bool{"the": true, "of": true, "your": true, "you": true, "do": true, "have": true, "in": true, "on": true, "for": true, "to": true, "and": true, "or": true, "a": true}
)

// words is the set of a text's lowercase words, without stopwords.
func words(s string) map[string]bool {
	set := map[string]bool{}
	for _, x := range wordRE.FindAllString(strings.ToLower(s), -1) {
		if !stopwords[x] {
			set[x] = true
		}
	}
	return set
}

// answerMap prints JSON {label: answer|null} for form field labels. A
// label gets the saved answer whose question words it covers best, at
// least half; a tie goes to the closest wording (fewest differing words).
func answerMap(profile string, labels []string) string {
	s, err := answers(profile)
	if err != nil {
		return "error: " + err.Error()
	}
	m := map[string]*string{}
	for _, l := range labels {
		labelWords, bestCover, bestDiff := words(l), 0.0, 0
		m[l] = nil
		for i, x := range s {
			questionWords, common := words(x.question), 0
			if len(questionWords) == 0 {
				continue
			}
			for word := range labelWords {
				if questionWords[word] {
					common++
				}
			}
			cover, diff := float64(common)/float64(len(questionWords)), len(labelWords)+len(questionWords)-2*common
			if cover >= 0.5 && (m[l] == nil || cover > bestCover || cover == bestCover && diff < bestDiff) {
				m[l], bestCover, bestDiff = &s[i].answer, cover, diff
			}
		}
	}
	var b strings.Builder
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false) // keep "R&D" readable, not "R\u0026D"
	if err := enc.Encode(m); err != nil {
		return "error: " + err.Error()
	}
	return strings.TrimSuffix(b.String(), "\n")
}

const (
	noPdftotext = "error: pdftotext is missing; install it with brew install poppler (macOS) or sudo apt install poppler-utils (Linux)"
	noCVs       = "error: no CV PDFs in profile/cv/"
)

// cvs lists the CV PDFs in profile/cv/ (.pdf in any case, skipping
// hidden files like macOS's ._ copies and following symlinks); each
// one's text goes beside it.
func cvs(profile string) []string {
	dir := filepath.Join(profile, "cv")
	entries, _ := os.ReadDir(dir)
	var pdfs []string
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if fi, err := os.Stat(path); err == nil && fi.Mode().IsRegular() && !strings.HasPrefix(e.Name(), ".") && strings.EqualFold(filepath.Ext(e.Name()), ".pdf") {
			pdfs = append(pdfs, path)
		}
	}
	return pdfs
}

// textOf is where a CV PDF's extracted text lives.
func textOf(pdf string) string { return strings.TrimSuffix(pdf, filepath.Ext(pdf)) + ".txt" }

// setup prepares the profile: it sets up the store, then extracts each CV PDF's text with
// pdftotext into a .txt beside it. Failures print first.
func setup(w world) string {
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	if err := store.Init(filepath.Join(w.Profile, "bpe.db")); err != nil {
		return "error: " + err.Error()
	}
	if _, err := exec.LookPath(w.Pdftotext); err != nil {
		return noPdftotext
	}
	pdfs := cvs(w.Profile)
	if len(pdfs) == 0 {
		return noCVs
	}
	var fails, done, written []string
	for _, pdf := range pdfs {
		txt := textOf(pdf)
		rel, _ := filepath.Rel(w.Profile, txt)
		written = append(written, rel) // extracted, or its old text removed
		if b, err := exec.Command(w.Pdftotext, "-layout", pdf, txt).CombinedOutput(); err != nil {
			os.Remove(txt) // never leave an older CV's text behind
			fails = append(fails, "error: "+filepath.ToSlash(rel)+": "+newlines.ReplaceAllString(strings.TrimSpace(string(b)+" "+err.Error()), " "))
		} else {
			if fi, err := os.Stat(pdf); err == nil {
				os.Chtimes(txt, fi.ModTime(), fi.ModTime()) // check compares the two
			}
			done = append(done, "extracted: "+filepath.ToSlash(rel))
		}
	}
	return strings.Join(append(fails, done...), "\n") + backup(w.Profile, "Extract CV text", written...)
}

// required are the details.toml fields every student fills in, and
// secretKeys the secrets.env keys: one mail app password per account.
var (
	required   = []string{"name", "phone", "dob", "cgpa", "degree", "roll", "college", "city", "timezone", "mail_since", "placement_day", "emails.offcampus", "emails.campus", "emails.placement"}
	secretKeys = []string{"MAIL_PASSWORD_OFFCAMPUS", "MAIL_PASSWORD_CAMPUS", "MAIL_PASSWORD_PLACEMENT"}
)

// secrets reads profile/secrets.env, the only place secrets live: one
// KEY=value per line, as a shell env file has them (# comments, an
// optional "export ", values optionally in quotes).
func secrets(profile string) (map[string]string, error) {
	b, err := readProfileFile(profile, "secrets.env")
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		m[strings.TrimSpace(strings.TrimPrefix(k, "export "))] = v
	}
	return m, nil
}

// setupProblems is one plain error line per thing missing from the
// student's setup.
func setupProblems(w world) []string {
	var p []string
	if _, err := exec.LookPath(w.Pdftotext); err != nil {
		p = append(p, noPdftotext)
	}
	if fi, err := os.Stat(w.Profile); err != nil || !fi.IsDir() {
		return append(p, "error: no profile/ folder; copy example-profile/ to profile/ and fill it in")
	}
	missingOrEmpty := func(file string, m map[string]string, err error, keys []string) {
		if err != nil {
			p = append(p, "error: "+err.Error())
			return
		}
		for _, k := range keys {
			if v, ok := m[k]; !ok {
				p = append(p, "error: "+file+": "+k+" is missing")
			} else if v == "" {
				p = append(p, "error: "+file+": "+k+" is empty")
			}
		}
	}
	d, err := details(w.Profile)
	missingOrEmpty("details.toml", d, err, required)
	for _, f := range []string{"answers.md", "stories.md", "lessons.md", "firms.md", "mail-rules.md"} {
		if _, err := readProfileFile(w.Profile, f); err != nil {
			p = append(p, "error: "+err.Error())
		}
	}
	pdfs := cvs(w.Profile)
	if len(pdfs) == 0 {
		p = append(p, noCVs)
	}
	for _, pdf := range pdfs {
		fi, err := os.Stat(textOf(pdf))
		if err != nil {
			p = append(p, "error: cv/"+filepath.Base(pdf)+" has no extracted text; run bpe setup")
		} else if pi, err := os.Stat(pdf); err == nil && fi.ModTime().Before(pi.ModTime()) {
			p = append(p, "error: cv/"+filepath.Base(pdf)+" changed since its text was extracted; run bpe setup")
		}
	}
	s, err := secrets(w.Profile)
	missingOrEmpty("secrets.env", s, err, secretKeys)
	if len(p) == 0 { // the files are all there, so the firm verbs' own complaints are the news
		if _, err := loadFirmSets(w); err != nil {
			p = append(p, "error: "+err.Error())
		}
	}
	return p
}
