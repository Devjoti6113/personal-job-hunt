package main

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// firmsWorld is fakeWorld with a firm lists file of made-up firms.
func firmsWorld(t *testing.T) world {
	w := fakeWorld(t)
	write(t, w, "firms.md", `# Firm lists

Prose above the first section is fine.

## closed
- Example Capital: rejected twice off-campus

## B
- Quillon: big HFT, branch-restricted
- KL Harbor Trust: quant role branch-restricted
- General Meridian: growth equity
- Tessel: hardware roles only
- Vela Street: puzzles first
- Errorsoft Labs: hires every year

## special
- Brightwater: a friend refers me; no other route

## aliases
- Harbor: KLHT
- KLHT: KL Harbor Trust
- K L Harbor: KL Harbor Trust
- Example Capital Pvt Ltd: Example Capital

## last year
- Northgate Futures: Trainee Trader
- Northgate Futures: Physical Design Engineer
- Lumenara Labs: Physical Design Engineer
- Lumenara Labs: VLSI Intern
- Corvid Systems: Infrastructure Engineer
- Corvid Systems: Electronic Trading Developer
- Corvid Systems: Basic Data Mining Analyst
- Halvane: Embedded Software Engineer
- Halvane: SDE, Silicon Engineering
- Ferrowind: Graduate Engineer Trainee (Mechanical)
`)
	write(t, w, "details.toml", "timezone = \"Asia/Kolkata\"\nplacement_day = \"2026-12-01\"\n")
	bpe(w, "setup") // sets up the store
	return w
}

// firmIs runs bpe firm <name> and wants exactly "<want>\n" and exit 0.
func firmIs(t *testing.T, w world, name, want string) {
	t.Helper()
	if out, code := bpe(w, "firm", name); out != want+"\n" || code != 0 {
		t.Errorf("bpe firm %q: got %q (exit %d), want %q (exit 0)", name, out, code, want)
	}
}

func TestFirmListsGiveStateAndReason(t *testing.T) {
	w := firmsWorld(t)
	firmIs(t, w, "Example Capital", "closed: rejected twice off-campus")
	firmIs(t, w, "Quillon", "B: big HFT, branch-restricted")
	firmIs(t, w, "Brightwater", "special: a friend refers me; no other route")
}

func TestOneFirmWrittenManyWaysIsOneFirm(t *testing.T) {
	w := firmsWorld(t)
	for _, name := range []string{"KLHT", "K L Harbor", "Harbor", "KL HarborTrust", "KLHarbor Trust", "kl harbor trust"} {
		firmIs(t, w, name, "B: quant role branch-restricted")
	}
	firmIs(t, w, "Example Capital Pvt. Ltd.", "closed: rejected twice off-campus")
	firmIs(t, w, "The Quillon Group", "B: big HFT, branch-restricted")
}

func TestNamesMatchOnWordPrefixOrADistinctiveFirstWord(t *testing.T) {
	w := firmsWorld(t)
	firmIs(t, w, "Quillon Research Capital", "B: big HFT, branch-restricted") // the listed name's words lead
	firmIs(t, w, "Example", "closed: rejected twice off-campus")              // the asked name's words lead
	firmIs(t, w, "Brightwater Tokyo", "special: a friend refers me; no other route")
	firmIs(t, w, "General Oatworks", "C: never on campus")  // a generic first word
	firmIs(t, w, "Vela Doe Bakery", "C: never on campus")   // a first word under 5 chars
	firmIs(t, w, "Tesselation Works", "C: never on campus") // a short name never absorbs a longer different one
}

// campusApp puts one campus-channel application into the fake world's
// store, as the college plug-in will; no verb logs one yet.
func campusApp(t *testing.T, w world, firm, role, status, note string) {
	t.Helper()
	schema, err := os.ReadFile("../../store/schema.sql")
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open("sqlite", filepath.Join(w.Profile, "bpe.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var n any
	if note != "" {
		n = note
	}
	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("INSERT INTO applications (firm, role, channel, status, note, url) VALUES (?, ?, 'campus', ?, ?, ?)",
		firm, role, status, n, "https://erp.example.org/"+firm+role); err != nil {
		t.Fatal(err)
	}
}

func TestCampusAndRejectionsRankBetweenTheLists(t *testing.T) {
	w := firmsWorld(t)
	campusApp(t, w, "Quillon Research", "QR", "submitted", "")                     // B listed, but campus wins
	campusApp(t, w, "BRIGHTWATER CAPITAL", "GSD", "closed", "rejected after test") // special still wins
	campusApp(t, w, "Northwind", "SDE", "closed", "rejected after interview")
	campusApp(t, w, "Contoso", "SDE", "closed", "not shortlisted")
	campusApp(t, w, "Fabrikam", "Analyst", "progress", "test on 3 Feb")
	campusApp(t, w, "Litware", "SDE", "progress", "not shortlisted for GD, moved to interview pool")
	campusApp(t, w, "Proseware", "SDE", "closed", "after interview: rejected")
	campusApp(t, w, "Relecloud", "SDE", "closed", "not selected")
	bpe(w, "add", "applications", "Tailspin", "SDE", "Pune", "https://jobs.example.com/t", "CV_Software", "closed:rejected by mail")
	bpe(w, "add", "applications", "Wideworld", "SDE", "Pune", "https://jobs.example.com/x", "CV_Software", "closed:not shortlisted")
	bpe(w, "add", "applications", "Adatum", "SDE", "Pune", "https://jobs.example.com/a", "CV_Software", "closed:got rejected by mail")
	bpe(w, "add", "applications", "Woodgrove", "SDE", "Pune", "https://jobs.example.com/g", "CV_Software", "closed:rejection received")
	bpe(w, "add", "applications", "Wingtip", "SDE", "Pune", "https://jobs.example.com/w", "CV_Software", "submitted")

	firmIs(t, w, "Quillon", "campus: campus application: QR")
	firmIs(t, w, "Brightwater", "special: a friend refers me; no other route")
	firmIs(t, w, "Northwind Traders", "closed: campus closed:rejected after interview")
	firmIs(t, w, "Contoso", "B: campus: not shortlisted")
	firmIs(t, w, "Fabrikam", "campus: campus application: Analyst")
	firmIs(t, w, "Litware", "campus: campus application: SDE") // still in process
	firmIs(t, w, "Proseware", "closed: campus closed:after interview: rejected")
	firmIs(t, w, "Relecloud", "closed: campus closed:not selected")
	firmIs(t, w, "Woodgrove", "closed: off-campus closed:rejection received")
	firmIs(t, w, "Adatum", "closed: off-campus closed:got rejected by mail")
	firmIs(t, w, "Tailspin", "closed: off-campus closed:rejected by mail")
	firmIs(t, w, "Wideworld", "closed: off-campus closed:not shortlisted") // off campus, not shortlisted is a rejection
	firmIs(t, w, "Wingtip", "C: never on campus")                          // an off-campus application alone isn't campus
}

func TestLastYearFirmsAreProtectedUntilThePlacementDay(t *testing.T) {
	w := firmsWorld(t)
	firmIs(t, w, "Lumenara Labs", "C: came last year for hardware/core roles only")
	firmIs(t, w, "Corvid Systems", "protected: came last year; connect only until 2026-12-01") // software roles with hardware words inside
	firmIs(t, w, "Ferrowind", "C: came last year for hardware/core roles only")
	firmIs(t, w, "Halvane", "protected: came last year; connect only until 2026-12-01") // software roles named for hardware
	w.Now = func() time.Time { return time.Date(2026, 11, 30, 18, 29, 0, 0, time.UTC) } // 23:59 on 30 Nov in Kolkata
	firmIs(t, w, "Northgate Futures", "protected: came last year; connect only until 2026-12-01")
	w.Now = func() time.Time { return time.Date(2026, 11, 30, 18, 30, 0, 0, time.UTC) } // midnight on 1 Dec in Kolkata
	firmIs(t, w, "Northgate Futures", "C: came last year, not on campus by 2026-12-01")
	firmIs(t, w, "Zenith Foods", "C: never on campus")
}

func TestFirmNeedsAPlacementDay(t *testing.T) {
	w := firmsWorld(t)
	write(t, w, "details.toml", "timezone = \"Asia/Kolkata\"\n")
	if out, code := bpe(w, "firm", "Lumenara Labs"); out != "error: details.toml: placement_day must be a date like 2026-12-01\n" || code != 1 {
		t.Fatalf("got %q (exit %d), want a placement_day error (exit 1)", out, code)
	}
}

func TestFirmsListsEveryKnownFirmInAState(t *testing.T) {
	w := firmsWorld(t)
	campusApp(t, w, "Quillon Research", "QR", "submitted", "")
	for state, want := range map[string]string{
		"B":         "Errorsoft Labs\nGeneral Meridian\nKL Harbor Trust\nTessel\nVela Street\n", // Quillon has left B for campus
		"campus":    "Quillon Research\n",
		"closed":    "Example Capital\n",
		"special":   "Brightwater\n",
		"protected": "Corvid Systems\nHalvane\nNorthgate Futures\n",
		"C":         "Ferrowind\nLumenara Labs\n",
	} {
		if out, code := bpe(w, "firms", state); out != want || code != 0 {
			t.Errorf("bpe firms %s: got %q (exit %d), want %q (exit 0)", state, out, code, want)
		}
	}
	if out, code := bpe(w, "firms", "A"); out != "error: no state A; want special, closed, campus, B, protected or C\n" || code != 1 {
		t.Errorf("bpe firms A: got %q (exit %d), want an unknown-state error (exit 1)", out, code)
	}
}

func TestFirmVerbsRefuseWithoutAProfile(t *testing.T) {
	w := firmsWorld(t)
	w.Profile = filepath.Join(w.Profile, "profile")
	for _, args := range [][]string{{"firm", "Acme"}, {"firms", "B"}} {
		if out, code := bpe(w, args...); out != "error: no profile/ folder here; run bpe from the project folder\n" || code != 1 {
			t.Errorf("bpe %v: got %q (exit %d), want the no-profile error (exit 1)", args, out, code)
		}
	}
}

func TestFirmVerbsRefuseBeforeSetup(t *testing.T) {
	w := firmsWorld(t)
	if err := os.Remove(filepath.Join(w.Profile, "bpe.db")); err != nil {
		t.Fatalf("bpe setup made no store: %v", err)
	}
	for _, args := range [][]string{{"firm", "Acme"}, {"firms", "B"}} {
		if out, code := bpe(w, args...); out != "error: the store isn't set up; run bpe setup\n" || code != 1 {
			t.Errorf("bpe %v: got %q (exit %d), want the no-store error (exit 1)", args, out, code)
		}
	}
	if _, err := os.Stat(filepath.Join(w.Profile, "bpe.db")); err == nil {
		t.Error("a refused firm verb created profile/bpe.db")
	}
}

func TestFirmNeedsATimeZone(t *testing.T) {
	w := firmsWorld(t)
	write(t, w, "details.toml", "placement_day = \"2026-12-01\"\n") // no zone must not mean UTC
	if out, code := bpe(w, "firm", "Lumenara Labs"); out != "error: details.toml: timezone must be a zone like Asia/Kolkata\n" || code != 1 {
		t.Fatalf("got %q (exit %d), want a timezone error (exit 1)", out, code)
	}
}

func TestFirmListsRefuseAnUnknownSection(t *testing.T) {
	w := firmsWorld(t)
	write(t, w, "firms.md", "## priority\n- Acme Labs: hires every year\n")
	if out, code := bpe(w, "firm", "Acme Labs"); !strings.HasPrefix(out, "error: firms.md line 1: unknown section") || code != 1 {
		t.Fatalf("got %q (exit %d), want an unknown-section error (exit 1)", out, code)
	}
}

func TestFirmListsRefuseAliasesThatNameNoFirm(t *testing.T) {
	w := firmsWorld(t)
	for aliases, want := range map[string]string{
		"- ECap: Example Capital\n- Example Capital: ECap\n": "error: firms.md: the aliases of ECap go round in a loop\n",
		"- ECap: Example Capital\n- ECap: Ecap Holdings\n":   "error: firms.md: alias ECap names two firms\n",
		"- : Example Capital\n":                              "error: firms.md: alias \": Example Capital\" names no firm\n",
		"- Pvt Ltd: Example Capital\n":                       "error: firms.md: alias \"Pvt Ltd: Example Capital\" names no firm\n",
	} {
		write(t, w, "firms.md", "## closed\n- Example Capital: done\n## aliases\n"+aliases)
		if out, code := bpe(w, "firm", "ECap"); out != want || code != 1 {
			t.Errorf("aliases %q: got %q (exit %d), want %q (exit 1)", aliases, out, code, want)
		}
	}
}

func TestFirmRefusesANameWithNoWords(t *testing.T) {
	w := firmsWorld(t)
	for _, name := range []string{"", "Pvt. Ltd."} {
		if out, code := bpe(w, "firm", name); out != "error: name a firm, like bpe firm \"Example Capital\"\n" || code != 1 {
			t.Errorf("bpe firm %q: got %q (exit %d), want a name error (exit 1)", name, out, code)
		}
	}
}
