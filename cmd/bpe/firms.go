package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// firmStates are a firm's states, in order of precedence. listStates are
// the ones a list decides; the rest come from last year's list.
var (
	firmStates = []string{"special", "closed", "campus", "B", "protected", "C"}
	listStates = firmStates[:4:4] // full slice, so an append copies
)

// listed is one line of a list: a firm and why. In "last" why is a role,
// and in "aliases" it is the name the alias stands for.
type listed struct{ name, why string }

// firmSets is everything that decides a firm's state.
type firmSets struct {
	lists        map[string][]listed // by firms.md section ("closed", "B", "special", "aliases", "last"), then "campus" and more from the store's applications
	aliases      map[string][]string // an alias's key -> the words of the name it stands for
	today        string              // the date in the student's time zone
	placementDay string              // the first placement day, from details.toml
}

// hardware matches a hardware or core role: a last-year firm that came only
// for those has no claim on a software student. Whole words only, so
// "Infrastructure" or "Electronic Trading" stay software, and a role that
// says software or SDE is software ("Embedded Software Engineer").
// ponytail: fixed word lists; a software role they call hardware takes its firm's protection. Add words as they show up.
// rejection matches a closed application's note that says it was turned down.
var rejection = regexp.MustCompile(`reject|not selected|regret`)

var software = regexp.MustCompile(`(?i)\b(software|sde)\b`)
var hardware = regexp.MustCompile(`(?i)\b(vlsi|fpga|asic|rtl|dft|physical design|design verification|analog|silicon|ic design|hardware|electrical|electronics|embedded|firmware|semiconductors?|mining engineer\w*|civil|structural|mechanical|chemical|metallurg\w*|aerospace)\b`)

var (
	notFirmChar   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	firmStopwords = map[string]bool{"the": true, "pvt": true, "private": true, "ltd": true, "limited": true, "llp": true,
		"inc": true, "co": true, "india": true, "group": true, "and": true}
)

// rawWords is a firm name's lowercase words minus stopwords.
func rawWords(name string) []string {
	var ws []string
	for _, x := range strings.Fields(notFirmChar.ReplaceAllString(strings.ToLower(name), " ")) {
		if !firmStopwords[x] {
			ws = append(ws, x)
		}
	}
	return ws
}

// words is a firm name's words, as the words of the name it is an alias of
// when it is one, following an alias of an alias.
func (s firmSets) words(name string) []string {
	ws := rawWords(name)
	for range s.aliases { // at most one hop per alias, so a loop of aliases ends
		a, ok := s.aliases[strings.Join(ws, "")]
		if !ok {
			break
		}
		ws = a
	}
	return ws
}

// genericFirst are first words too common to tell two firms apart.
var genericFirst = map[string]bool{"general": true, "global": true, "capital": true, "first": true, "united": true,
	"national": true, "international": true, "american": true, "indian": true, "quant": true}

// same says whether two names are one firm: equal keys (the words joined,
// so "KL HarborTrust" is "KLHarbor Trust"), one name's words a prefix of
// the other's ("Quillon" and "Quillon Research Capital"), or a shared first
// word of 5+ letters that isn't generic ("Brightwater Tokyo" and
// "Brightwater Global Markets").
// ponytail: the first-word rule also joins sister firms of one group; list the group's word in genericFirst if that bites.
func (s firmSets) same(a, b string) bool {
	wa, wb := s.words(a), s.words(b)
	if len(wa) == 0 || len(wb) == 0 {
		return false
	}
	n := min(len(wa), len(wb))
	return strings.Join(wa, "") == strings.Join(wb, "") || slices.Equal(wa[:n], wb[:n]) ||
		wa[0] == wb[0] && utf8.RuneCountInString(wa[0]) >= 5 && !genericFirst[wa[0]]
}

// firmSections maps each firms.md section heading to its list.
var firmSections = map[string]string{"closed": "closed", "b": "B", "special": "special", "aliases": "aliases", "last year": "last"}

// loadFirmSets reads the firm lists file, the placement day and the
// store's applications.
func loadFirmSets(w world) (firmSets, error) {
	if err := needProfile(w.Profile); err != nil {
		return firmSets{}, err
	}
	d, err := details(w.Profile)
	if err != nil {
		return firmSets{}, err
	}
	if _, err := time.Parse(time.DateOnly, d["placement_day"]); err != nil {
		return firmSets{}, errors.New("details.toml: placement_day must be a date like 2026-12-01")
	}
	loc, err := zone(d)
	if err != nil {
		return firmSets{}, err
	}
	b, err := readProfileFile(w.Profile, "firms.md")
	if err != nil {
		return firmSets{}, err
	}
	s := firmSets{lists: map[string][]listed{}, aliases: map[string][]string{}, today: w.Now().In(loc).Format(time.DateOnly), placementDay: d["placement_day"]}
	section := ""
	for i, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.TrimSpace(line)
		if h, ok := strings.CutPrefix(line, "## "); ok {
			if section, ok = firmSections[strings.ToLower(strings.TrimSpace(h))]; !ok {
				return firmSets{}, fmt.Errorf("firms.md line %d: unknown section %q; want closed, B, special, aliases or last year", i+1, line)
			}
			continue
		}
		item, ok := strings.CutPrefix(line, "- ")
		if !ok || section == "" {
			continue // prose
		}
		name, why, ok := strings.Cut(item, ":")
		if !ok {
			return firmSets{}, fmt.Errorf("firms.md line %d: want - Name: reason", i+1)
		}
		s.lists[section] = append(s.lists[section], listed{strings.TrimSpace(name), strings.TrimSpace(why)})
	}
	for _, a := range s.lists["aliases"] { // raw words, so the order of the lines doesn't matter
		if len(rawWords(a.name)) == 0 || len(rawWords(a.why)) == 0 {
			return firmSets{}, fmt.Errorf("firms.md: alias %q names no firm", a.name+": "+a.why)
		}
		k, to := strings.Join(rawWords(a.name), ""), rawWords(a.why)
		if k == strings.Join(to, "") {
			continue // the same words already: "Acme Pvt Ltd" for "Acme"
		}
		if had, ok := s.aliases[k]; ok && !slices.Equal(had, to) {
			return firmSets{}, fmt.Errorf("firms.md: alias %s names two firms", a.name)
		}
		s.aliases[k] = to
	}
	for _, a := range s.lists["aliases"] {
		if _, ok := s.aliases[strings.Join(s.words(a.name), "")]; ok { // still an alias after every hop
			return firmSets{}, fmt.Errorf("firms.md: the aliases of %s go round in a loop", a.name)
		}
	}
	db := filepath.Join(w.Profile, "bpe.db")
	if _, err := os.Stat(db); err != nil { // reading must not create it
		return firmSets{}, errors.New("the store isn't set up; run bpe setup")
	}
	apps, err := store.Applications(db)
	if err != nil {
		return firmSets{}, err
	}
	for _, a := range apps {
		note := strings.ToLower(a.Note)
		// ponytail: reads a closed application's note; a rejection worded otherwise stays open. Add wordings as they show up.
		closed := a.Status == "closed"
		rejected := closed && rejection.MatchString(note)
		notShortlisted := closed && strings.Contains(note, "not shortlisted")
		switch {
		case a.Channel == "off" && (rejected || notShortlisted):
			s.lists["closed"] = append(s.lists["closed"], listed{a.Firm, "off-campus closed:" + a.Note})
		case a.Channel != "campus":
		case rejected:
			s.lists["closed"] = append(s.lists["closed"], listed{a.Firm, "campus closed:" + a.Note})
		case notShortlisted:
			s.lists["B"] = append(s.lists["B"], listed{a.Firm, "campus: not shortlisted"})
		default:
			s.lists["campus"] = append(s.lists["campus"], listed{a.Firm, "campus application: " + a.Role})
		}
	}
	return s, nil
}

// state is a firm's state and why.
func (s firmSets) state(name string) (string, string) {
	for _, st := range listStates {
		for _, f := range s.lists[st] {
			if s.same(f.name, name) {
				return st, f.why
			}
		}
	}
	var roles []string
	for _, f := range s.lists["last"] {
		if s.same(f.name, name) {
			roles = append(roles, f.why)
		}
	}
	switch {
	case len(roles) == 0:
		return "C", "never on campus"
	case !slices.ContainsFunc(roles, func(r string) bool { return !hardware.MatchString(r) || software.MatchString(r) }):
		return "C", "came last year for hardware/core roles only"
	case s.today < s.placementDay:
		return "protected", "came last year; connect only until " + s.placementDay
	}
	return "C", "came last year, not on campus by " + s.placementDay
}

// firm prints one firm's state: bpe firm <name>.
func firm(w world, name string) string {
	if len(rawWords(name)) == 0 {
		return "error: name a firm, like bpe firm \"Example Capital\""
	}
	s, err := loadFirmSets(w)
	if err != nil {
		return "error: " + err.Error()
	}
	st, why := s.state(name)
	return st + ": " + why
}

// firms lists every known firm in one state, one per line: bpe firms <state>.
// A firm known under several names is listed once, under its first.
func firms(w world, state string) string {
	if !slices.Contains(firmStates, state) {
		return "error: no state " + state + "; want " + strings.Join(firmStates[:len(firmStates)-1], ", ") + " or " + firmStates[len(firmStates)-1]
	}
	s, err := loadFirmSets(w)
	if err != nil {
		return "error: " + err.Error()
	}
	var known, in []string // ponytail: same() over every pair; index by first word if the lists grow to thousands
	for _, l := range append(listStates, "last") {
		for _, f := range s.lists[l] {
			if !slices.ContainsFunc(known, func(k string) bool { return s.same(k, f.name) }) {
				known = append(known, f.name)
			}
		}
	}
	for _, f := range known {
		if st, _ := s.state(f); st == state {
			in = append(in, f)
		}
	}
	slices.SortFunc(in, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
	return strings.Join(in, "\n")
}
