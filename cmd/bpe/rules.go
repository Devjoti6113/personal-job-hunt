package main

import (
	"fmt"
	"maps"
	"net/mail"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// The kinds of entry a mail-rules.md section holds.
const (
	phrases  = iota // matched anywhere in the text, ignoring case
	senders         // whole parts of the sender's address, between @ and dots
	patterns        // RE2 regular expressions, ignoring case
)

// ruleSections are the sections of profile/mail-rules.md and the kind of
// entry each holds.
var ruleSections = map[string]int{
	"bounce": patterns, "linkedin senders": senders, "linkedin messages": phrases, "placement senders": phrases,
	"placement noise subjects": patterns, "job alert subjects": patterns, "noise senders": senders, "noise subjects": patterns,
	"rejection": patterns, "conditional clauses": patterns, "not rejection subjects": phrases, "offer": phrases,
	"reply subjects": patterns, "done subjects": phrases, "test subjects": patterns, "not test subjects": phrases,
	"ack subjects": phrases, "progress": phrases, "ack": phrases, "noise phrases": phrases, "robot senders": patterns,
}

// mailRules is profile/mail-rules.md: the data the classifier runs on.
// A section left out has no entries.
type mailRules struct {
	list map[string][]string       // phrases and senders, in lower case
	re   map[string]*regexp.Regexp // each pattern section, its entries joined
}

// loadMailRules reads profile/mail-rules.md: "## <section>" headings, each
// followed by "- <entry>" lines. Other lines are notes.
func loadMailRules(profile string) (*mailRules, error) {
	b, err := readProfileFile(profile, "mail-rules.md")
	if err != nil {
		return nil, err
	}
	r, pats, sec := &mailRules{list: map[string][]string{}, re: map[string]*regexp.Regexp{}}, map[string][]string{}, ""
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if h, ok := strings.CutPrefix(line, "## "); ok {
			sec = strings.ToLower(strings.TrimSpace(h))
			if _, ok := ruleSections[sec]; !ok {
				return nil, fmt.Errorf("mail-rules.md line %d: no section %q; the sections are %s",
					i+1, sec, strings.Join(slices.Sorted(maps.Keys(ruleSections)), ", "))
			}
			continue
		}
		e, ok := strings.CutPrefix(line, "- ")
		if e = strings.TrimSpace(e); !ok || sec == "" || e == "" {
			continue
		}
		if ruleSections[sec] == patterns {
			if _, err := regexp.Compile(e); err != nil {
				return nil, fmt.Errorf("mail-rules.md line %d: %v", i+1, err)
			}
			pats[sec] = append(pats[sec], e)
		} else {
			r.list[sec] = append(r.list[sec], strings.ToLower(e))
		}
	}
	for sec, ps := range pats {
		r.re[sec] = regexp.MustCompile("(?i)(?:" + strings.Join(ps, ")|(?:") + ")")
	}
	return r, nil
}

// has reports whether text holds one of a phrase section's phrases.
func (r *mailRules) has(sec, text string) bool {
	return slices.ContainsFunc(r.list[sec], func(p string) bool { return strings.Contains(text, p) })
}

// is reports whether one of a pattern section's patterns matches text.
func (r *mailRules) is(sec, text string) bool { return r.re[sec] != nil && r.re[sec].MatchString(text) }

// from reports whether one of a sender section's entries is a whole part
// of the address: axis matches statements@axis.bank.example.com, not praxis.example.com.
func (r *mailRules) from(sec, addr string) bool {
	for _, e := range r.list[sec] {
		for i := 0; ; {
			j := strings.Index(addr[i:], e)
			if j < 0 {
				break
			}
			j += i
			k := j + len(e)
			if (j == 0 || addr[j-1] == '@' || addr[j-1] == '.') && (k == len(addr) || addr[k] == '.' || addr[k] == '@') {
				return true
			}
			i = j + 1
		}
	}
	return false
}

// address is the bare address of a From line, in lower case.
func address(sender string) string {
	if a, err := mail.ParseAddress(sender); err == nil {
		return strings.ToLower(a.Address)
	}
	return strings.ToLower(sender)
}

const bodyHead, bodyFoot = 1000, 500 // judgement phrases sit near a mail's start; "unsubscribe" sits in its footer

// classify sorts one mail into its class. It is pure: me are the
// student's own addresses, and known says the sender is a firm or person
// already in the store, which no noise rule ever drops (a mis-sort lands
// in pending).
func classify(r *mailRules, me []string, known bool, sender, subject, body string) string {
	s := strings.ToLower(sender)
	subject = strings.ReplaceAll(subject, "’", "'")
	runes := []rune(strings.ReplaceAll(body, "’", "'"))
	if len(runes) > bodyHead+5+bodyFoot {
		runes = slices.Concat(runes[:bodyHead], []rune(" ... "), runes[len(runes)-bodyFoot:])
	}
	body = strings.ToLower(string(runes))
	head := " " + strings.ToLower(subject) + " "
	text := head + string([]rune(body)[:min(bodyHead, len([]rune(body)))]) + " "
	plain := text
	if re := r.re["conditional clauses"]; re != nil {
		plain = re.ReplaceAllString(text, " ")
	}
	testSubject := head
	for _, p := range r.list["not test subjects"] {
		testSubject = strings.ReplaceAll(testSubject, p, " ")
	}
	addr, robot := address(sender), r.is("robot senders", s)
	switch {
	case slices.ContainsFunc(me, func(a string) bool { return addr == strings.ToLower(a) }):
		return "sent"
	case r.is("bounce", sender) || r.is("bounce", subject):
		return "bounce"
	case r.from("linkedin senders", addr):
		if r.has("linkedin messages", s+" "+head) {
			return "linkedin"
		}
		return "noise"
	case r.has("placement senders", s):
		if r.is("placement noise subjects", subject) {
			return "noise"
		}
		return "placecom"
	case r.is("job alert subjects", subject): // even from a known firm
		return "noise"
	case !known && (r.from("noise senders", addr) || r.is("noise subjects", subject)):
		return "noise"
	case r.is("rejection", plain) && !r.has("not rejection subjects", head):
		return "rejection"
	case r.has("offer", text):
		return "offer"
	case r.is("reply subjects", subject) && !robot && !r.has("ack", text): // a person wrote back
		return "human-asks"
	case r.has("done subjects", head):
		return "ack"
	case r.is("test subjects", testSubject):
		return "progress"
	case r.has("ack subjects", head):
		return "ack"
	case r.has("progress", plain):
		return "progress"
	case r.has("ack", text):
		return "ack"
	case !known && (r.has("noise phrases", body) || robot):
		return "noise"
	}
	return "human-asks"
}

var nonWord = regexp.MustCompile(`\W`)

// firmOf is the one logged firm a mail names, else "". A hit inside
// another hit is dropped (Goldman Sachs inside Goldman Sachs AM), and two
// distinct firms name none: never a guess.
func firmOf(firms []string, sender, subject string) string {
	hits := firmHits(firms, sender, subject)
	hits = slices.DeleteFunc(slices.Clone(hits), func(f string) bool {
		return slices.ContainsFunc(hits, func(g string) bool { return g != f && strings.Contains(g, f) })
	})
	if len(hits) == 1 {
		return hits[0]
	}
	return ""
}

// firmHits are the logged firms a mail names: each whose name is a whole
// word, in its logged casing, in the sender or subject, or whose name
// without punctuation is a label of the sender's domain.
func firmHits(firms []string, sender, subject string) []string {
	addr := address(sender)
	var labels []string
	if at := strings.LastIndex(addr, "@"); at >= 0 {
		labels = strings.Split(addr[at+1:], ".")
		labels = labels[:len(labels)-1] // the top-level domain names no firm
	}
	text := sender + " " + subject
	var hits []string
	for _, f := range firms {
		bare := strings.ToLower(nonWord.ReplaceAllString(f, ""))
		if bare != "" && (wholeWord(text, f) || slices.Contains(labels, bare)) {
			hits = append(hits, f)
		}
	}
	return hits
}

// wholeWord reports whether word appears in text with no letter, digit or
// _ on either side.
func wholeWord(text, word string) bool {
	isWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	for i := 0; ; {
		j := strings.Index(text[i:], word)
		if j < 0 {
			return false
		}
		j += i
		before, _ := utf8.DecodeLastRuneInString(text[:j])
		after, _ := utf8.DecodeRuneInString(text[j+len(word):])
		if !isWord(before) && !isWord(after) {
			return true
		}
		i = j + 1
	}
}

const month = `(jan(?:uary)?|feb(?:ruary)?|mar(?:ch)?|apr(?:il)?|may|june?|july?|aug(?:ust)?|sep(?:t(?:ember)?)?|oct(?:ober)?|nov(?:ember)?|dec(?:ember)?)\b\.?`

var (
	// dateRe is "20 Nov 2026", "20-Nov-2026", "3rd of January" or "Nov 20, 2026"; the year is optional.
	dateRe = regexp.MustCompile(`(?i)\b(?:(\d{1,2})(?:st|nd|rd|th)?[ -](?:of )?` + month + `(?:[ ,-]+(20\d{2}))?|` + month + ` (\d{1,2})(?:st|nd|rd|th)?\b(?:,? (20\d{2}))?)`) // a year is 20xx: "1530 hrs" is a time
	// timeRe is a time right after a date: "at 3 pm", ", 05:00 PM", " 18:54".
	timeRe = regexp.MustCompile(`(?i)^,?\s*(?:at |@ ?|from )?(\d{1,2})(?::(\d{2}))?\s*(am|pm|a\.m\.|p\.m\.)?`)
	// zoneRe is a named zone after the time. Upper case only: "ist" is no zone.
	zoneRe = regexp.MustCompile(`^\s*\(?(UTC|GMT|HKT|SGT|BST|CET|EST|EDT|IST)\b`)
	// quotedRe is a forwarded mail's header block, From line first, or a
	// quoted reply's "On ... wrote:" line: their dates name no start.
	quotedRe = regexp.MustCompile(`(?im)^[ \t>]*from:.*\n(?:[ \t>]*(?:date|sent|to|cc|subject):.*\n?)+|^[ \t>]*on .{0,80}(?:\n[ \t>]*.{0,80})?wrote:.*$`) // a mail client may wrap "On ... wrote:" once
	zones    = map[string]int{"UTC": 0, "GMT": 0, "HKT": 480, "SGT": 480, "BST": 60, "CET": 60, "EST": -300, "EDT": -240, "IST": 330}
)

// when is the start a mail names, in loc: the first date that has a time,
// else the first date, as "2006-01-02T15:04" or "2006-01-02", else "". A
// date without a year takes sent's, or the next year's when it would fall
// more than 30 days before sent: "3 Jan" in December is next January.
func when(text string, sent time.Time, loc *time.Location) string {
	text = quotedRe.ReplaceAllString(text, " ")
	sent = sent.In(loc)
	first := ""
	for _, m := range dateRe.FindAllStringSubmatchIndex(text, -1) {
		g := func(i int) string {
			if m[2*i] < 0 {
				return ""
			}
			return text[m[2*i]:m[2*i+1]]
		}
		day, mon, year := g(1), g(2), g(3)
		if day == "" {
			day, mon, year = g(5), g(4), g(6)
		}
		mm, _ := time.Parse("Jan", strings.ToUpper(mon[:1])+strings.ToLower(mon[1:3]))
		d, _ := strconv.Atoi(day)
		y, _ := strconv.Atoi(year)
		if y == 0 {
			y = sent.Year()
			// The date falls from 30 days before sent to 335 after, by day.
			cut := time.Date(sent.Year(), sent.Month(), sent.Day()-30, 0, 0, 0, 0, loc)
			if at := time.Date(y, mm.Month(), d, 0, 0, 0, 0, loc); at.Before(cut) {
				y++
			} else if !at.Before(cut.AddDate(1, 0, 0)) {
				y--
			}
		}
		date := time.Date(y, mm.Month(), d, 0, 0, 0, 0, loc)
		if date.Day() != d {
			continue // 31 Nov
		}
		if first == "" {
			first = date.Format(time.DateOnly) // kept when no date has a good time
		}
		rest := text[m[1]:]
		t := timeRe.FindStringSubmatch(rest)
		if t == nil || t[2] == "" && t[3] == "" {
			continue
		}
		h, _ := strconv.Atoi(t[1])
		mi, _ := strconv.Atoi(t[2])
		if ap := strings.ToLower(t[3]); ap != "" {
			if h < 1 || h > 12 {
				continue
			}
			h %= 12
			if ap[0] == 'p' {
				h += 12
			}
		}
		if h > 23 || mi > 59 {
			continue
		}
		zone := loc
		if z := zoneRe.FindStringSubmatch(rest[len(t[0]):]); z != nil {
			zone = time.FixedZone(z[1], zones[z[1]]*60)
		}
		return time.Date(y, mm.Month(), d, h, mi, 0, 0, zone).In(loc).Format("2006-01-02T15:04") // wall time, even on a clock-change day
	}
	return first
}
