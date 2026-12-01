package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// maxWords caps a message's words by channel: short DMs get the most replies.
var maxWords = map[string]int{"email": 100, "dm": 50, "inmail": 50}

// maxInviteChars caps an invite's note in characters: an intro only, under
// LinkedIn's hard cap of 300.
const maxInviteChars = 200

// channels are the ways a message goes out; campus is the college channel.
// ponytail: each channel's rules are branches in msgCheck; move them beside
// the channel once channels become plug-ins (ticket 13 on).
var channels = []string{"email", "dm", "inmail", "invite", "reply", "form", "campus"}

// label matches a line that starts with a draft's scaffolding, like
// "Hook:", "Option 2:" or "**Body:**", left in by mistake; group 1 is the
// label without its markup. Only markup or a number may come before the
// colon, so "Ask me after 5:30" is a sentence.
var label = regexp.MustCompile(`(?im)^\W*(?:\d+[.)]\W*)?((?:blurb|body|opener|hook|ask|draft|message|note|intro|cta|closing|sign[- ]?off|option|version|fact|bullet|subject)\b[ \t\d]*?)[*_ \t]*:`)

// formKey matches a form's JSON key and its colon: the firm's words, not
// the student's, so only the answers are checked.
var formKey = regexp.MustCompile(`"(?:[^"\\\n]|\\.)*"\s*:`)

// subject matches an email's or an InMail's first line when it is the subject, markup and all.
var subject = regexp.MustCompile(`(?i)^\W*subject\b[*_ \t]*:`)

// flattery is phrases that read as flattery, filler or AI-written, matched
// as whole words ("gently", not "urgently"), ignoring case; the em dash
// anywhere.
var flattery = []string{"—", "hope you", "fellow", "passionate", "inspiring", "leverage", "i'd love", "bumping", "gently",
	"quick update", "just checking in", "rare fit", "excited", "no worries", "no pressure", "totally understand", "sorry to",
	"admire", "impressive", "big fan", "huge fan", "amazing", "incredible", "love what you"}

// flatteryRes is each flattery phrase compiled, in the same order.
var flatteryRes = func() []*regexp.Regexp {
	var res []*regexp.Regexp
	for _, f := range flattery {
		re := regexp.QuoteMeta(f)
		if f != "—" {
			re = `\b` + strings.ReplaceAll(re, " ", `\s+`) + `\b` // across a line break too
		}
		res = append(res, regexp.MustCompile(re))
	}
	return res
}()

// placeholder matches a gap left to fill in: a short <…>, […] or {…}, or a
// TODO, TBD, XXX or lorem (any case; "todo app" is prose). Brackets around a quote are JSON,
// like a form's one-line answers; <…> with an @ or :// is an address; […] keeps a "(" after
// it, so a Markdown link's text can be told apart.
var placeholder = regexp.MustCompile(`<[^<>@\n]{1,40}>|\[[^\[\]"\n]{1,40}\]\(?|\{[^{}"\n]{0,40}\}|\b(?:TODO|TBD|XXX|(?i:lorem))\b`)

// numList matches a JSON list of numbers, like a form's "[1, 2]".
var numList = regexp.MustCompile(`^\[[\s.,]*\d[\d\s.,]*\]$`)

// claim matches a whole number. Only one with a "." "," or "%" is checked,
// and it must be one of the CV's own numbers: "2.4%" is not on a CV that
// says "12.4%".
// ponytail: plain integers ("Rank 24") and named facts go unchecked; match them against the CV once a wrong one reaches review.
// ponytail: dates and times ("10.30", "01.12.2026") count as claims too, as the ticket asks; skip them if they flag real drafts.
var claim = regexp.MustCompile(`\d[\d,.]*\d%?|\d%`)

// cvFacts is the extracted text of CV variant cv (a PDF's name in
// profile/cv/ without .pdf), or of every variant when cv is "", and
// whether any PDF matched. A PDF without its text is an error.
// ponytail: cv must be the file's exact stem ("CV_Quant", not "cv_quant.pdf"); fold case and .pdf if that trips the agent.
func cvFacts(profile, cv string) (string, bool, error) {
	var b strings.Builder
	found := false
	for _, pdf := range cvs(profile) {
		name := strings.TrimSuffix(filepath.Base(pdf), filepath.Ext(pdf))
		if cv == "" || name == cv {
			t, err := os.ReadFile(textOf(pdf))
			if err != nil {
				return "", false, fmt.Errorf("no text for %s; run bpe setup", name)
			}
			b.Write(t)
			b.WriteByte('\n')
			found = true
		}
	}
	return b.String(), found, nil
}

// msgCheck checks a draft before it is queued for review:
// bpe msg check <channel> <firm|-> <file> [CV]. It prints one line per
// violation, or "ok".
func msgCheck(w world, args []string) string {
	channel, cv := args[0], ""
	if len(args) > 3 {
		if cv = args[3]; strings.TrimSpace(cv) == "" { // an unset variable would check claims against every CV
			return "error: name a CV, or leave it out"
		}
	}
	if !slices.Contains(channels, channel) { // a typo would skip the channel's rules
		return "error: no channel " + channel + "; want " + strings.Join(channels[:len(channels)-1], ", ") + " or " + channels[len(channels)-1]
	}
	firm := args[1]
	if firm == "-" && channel != "reply" { // only a thread that already exists has no firm to gate
		return "error: - skips the firm gate only for a reply; name the firm"
	}
	if firm != "-" && len(rawWords(firm)) == 0 { // an unset variable would skip the firm gate
		return "error: name a firm, or - for a reply in a thread"
	}
	b, err := os.ReadFile(args[2])
	if err != nil {
		return "error: " + err.Error()
	}
	text := strings.TrimSpace(strings.TrimPrefix(string(b), "\ufeff"))
	if channel == "form" {
		text = formKey.ReplaceAllString(text, `"":`) // still JSON, so braces around an answer are no placeholder
	}
	body := text
	if (channel == "email" || channel == "inmail") && subject.MatchString(text) {
		_, body, _ = strings.Cut(text, "\n")
	}
	var v []string
	if strings.TrimSpace(body) == "" {
		v = append(v, "empty draft")
	}
	if channel != "form" { // a form's answers are JSON keyed by its labels
		for _, m := range label.FindAllStringSubmatch(body, -1) {
			v = append(v, "label: "+m[1]+":")
		}
	}
	lower := strings.ReplaceAll(strings.ToLower(text), "’", "'") // a curly apostrophe too
	for i, re := range flatteryRes {
		if re.MatchString(lower) {
			v = append(v, fmt.Sprintf("flattery: %q", flattery[i]))
		}
	}
	if cv == "" && channel == "email" {
		v = append(v, "email without a CV")
	}
	var claims []string
	for _, n := range claim.FindAllString(text, -1) {
		if strings.ContainsAny(n, ".,%") {
			claims = append(claims, n)
		}
	}
	switch facts, found, err := cvFacts(w.Profile, cv); {
	case cv == "" && len(claims) == 0: // nothing to check against a CV
	case err != nil:
		v = append(v, err.Error()) // claims wait for the text
	case cv != "" && !found:
		v = append(v, "no CV file profile/cv/"+cv+".pdf")
	case !found:
		v = append(v, strings.TrimPrefix(noCVs, "error: "))
	default:
		on := cv
		if cv == "" {
			on = "any CV"
		}
		onCV := claim.FindAllString(facts, -1)
		for _, n := range claims {
			if !slices.Contains(onCV, n) {
				v = append(v, "claim not in "+on+": "+n)
			}
		}
	}
	if n := len(strings.Fields(body)); maxWords[channel] > 0 && n > maxWords[channel] {
		v = append(v, fmt.Sprintf("%d words > %d for %s", n, maxWords[channel], channel))
	}
	if n := utf8.RuneCountInString(text); channel == "invite" && n > maxInviteChars {
		v = append(v, fmt.Sprintf("%d chars > %d for invite", n, maxInviteChars))
	}
	for _, p := range placeholder.FindAllString(text, -1) {
		if strings.HasSuffix(p, "(") || numList.MatchString(p) || strings.Contains(p, "://") {
			continue // a Markdown link's text, a list of numbers, or a URL
		}
		v = append(v, "placeholder: "+p)
	}
	if firm != "-" { // - is a reply in a thread that already exists
		s, err := loadFirmSets(w)
		if err != nil {
			return "error: " + err.Error()
		}
		// closed: never; campus: only on campus, or a form; protected: connect only
		if st, why := s.state(firm); st == "closed" || st == "campus" && channel != "form" && channel != "campus" || st == "protected" && channel != "invite" {
			v = append(v, "firm "+st+": "+why)
		}
	}
	if len(v) == 0 {
		return "ok"
	}
	var lines []string // each problem once, though the draft repeats it
	for _, l := range v {
		if !slices.Contains(lines, l) {
			lines = append(lines, l)
		}
	}
	return strings.Join(lines, "\n")
}
