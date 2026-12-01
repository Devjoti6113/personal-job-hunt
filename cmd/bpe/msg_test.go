package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// goodEmail is a fake cold email whose numbers are all on CV_Quant.
const goodEmail = `Subject: Full-time quant role - Asha Rao (can start now)

Hi Ann,

I build trading research tools. My backtest of a momentum strategy on Asian venues returned 12.4% a year at a 3.4 Sharpe.

Are you hiring a junior quant researcher this year? My CV is attached.

Asha`

// goodDM is a fake LinkedIn DM with no claims to check.
const goodDM = "Hi Ann, I saw your post on the vol desk. Are you hiring this year? Happy to share my CV."

// cvWorld is firmsWorld plus two fake CV variants, each a PDF with its
// extracted text beside it.
func cvWorld(t *testing.T) world {
	w := firmsWorld(t)
	if err := os.Mkdir(filepath.Join(w.Profile, "cv"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"CV_Quant": "Asha Rao\nMomentum backtest: 12.4% a year, 3.4 Sharpe\n",
		"CV_Data":  "Asha Rao\nImage classifier: 99.58% accuracy\n",
	} {
		write(t, w, "cv/"+name+".pdf", "%PDF-1.4 fake")
		write(t, w, "cv/"+name+".txt", text)
	}
	return w
}

// checkDraft saves draft to a file and runs bpe msg check <channel> <firm> <file> [cv].
func checkDraft(t *testing.T, w world, channel, firm, draft string, cv ...string) (string, int) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "draft.txt")
	if err := os.WriteFile(path, []byte(draft), 0o644); err != nil {
		t.Fatal(err)
	}
	return bpe(w, append([]string{"msg", "check", channel, firm, path}, cv...)...)
}

func TestACleanDraftPrintsOk(t *testing.T) {
	w := cvWorld(t)
	for _, c := range []struct {
		channel, draft string
		cv             []string
	}{{"email", goodEmail, []string{"CV_Quant"}}, {"dm", goodDM, nil}} {
		wantOK(t, w, c.channel, "Acme", c.draft, c.cv...)
	}
}

// wantOK runs the check and wants exactly "ok" and exit 0.
func wantOK(t *testing.T, w world, channel, firm, draft string, cv ...string) {
	t.Helper()
	if out, code := checkDraft(t, w, channel, firm, draft, cv...); out != "ok\n" || code != 0 {
		t.Errorf("%s to %s: got %q (exit %d), want \"ok\" (exit 0)", channel, firm, out, code)
	}
}

// wantError wants exactly want and exit 1.
func wantError(t *testing.T, out string, code int, want string) {
	t.Helper()
	if out != want+"\n" || code != 1 {
		t.Errorf("got %q (exit %d), want %q (exit 1)", out, code, want)
	}
}

// wantViolation runs the check and wants exit 1 with want among its lines.
func wantViolation(t *testing.T, w world, channel, firm, draft, want string, cv ...string) {
	t.Helper()
	out, code := checkDraft(t, w, channel, firm, draft, cv...)
	if code != 1 || !strings.Contains("\n"+out, "\n"+want+"\n") {
		t.Errorf("got %q (exit %d), want a line %q (exit 1)", out, code, want)
	}
}

func TestLongMessagesAreFlagged(t *testing.T) {
	w := cvWorld(t)
	words40 := strings.Repeat(" word", 40)
	wantOK(t, w, "email", "Acme", goodEmail+strings.Repeat(" word", 62), "CV_Quant") // the subject is not counted
	wantViolation(t, w, "email", "Acme", goodEmail+strings.Repeat(" word", 63), "101 words > 100 for email", "CV_Quant")
	wantViolation(t, w, "dm", "Acme", goodDM+words40, "60 words > 50 for dm")
	wantViolation(t, w, "inmail", "Acme", goodDM+words40, "60 words > 50 for inmail")
	wantViolation(t, w, "invite", "Acme", strings.Repeat("x", 210), "210 chars > 200 for invite")
	wantOK(t, w, "invite", "Acme", strings.Repeat("é", 200))
}

func TestLabelLinesAreFlaggedExceptInForms(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "Hi Ann,", "Hook: Hi Ann,", 1), "label: Hook:", "CV_Quant")
	wantViolation(t, w, "dm", "Acme", "**Body:** "+goodDM, "label: Body:")
	wantViolation(t, w, "dm", "Acme", "Option 2: "+goodDM, "label: Option 2:")
	wantOK(t, w, "dm", "Acme", "Ask me after 5:30 pm if easier.\n"+goodDM)
	wantOK(t, w, "dm", "Acme", "Intro to ML: an A grade.\n"+goodDM)
	wantViolation(t, w, "dm", "Acme", "subject: hiring\n"+goodDM, "label: subject:")
	form := "{\n \"Subject\": \"Finance\",\n \"Note to the recruiter\": \"None\"\n}"
	wantOK(t, w, "form", "Acme", form)
}

func TestFlatteryAndFillerAreFlagged(t *testing.T) {
	w := cvWorld(t)
	for _, c := range []struct{ add, want string }{
		{"I admire your work.", `flattery: "admire"`},
		{"I Hope You are well.", `flattery: "hope you"`},
		{"I’d love to chat.", `flattery: "i'd love"`},
		{"Just checking in on this.", `flattery: "just checking in"`},
		{"I'm a huge fan of the desk.", `flattery: "huge fan"`},
		{"Your fund — a rare fit.", `flattery: "—"`},
	} {
		wantViolation(t, w, "dm", "Acme", goodDM+" "+c.add, c.want)
	}
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "(can start now)", "(excited to start)", 1), `flattery: "excited"`, "CV_Quant")
}

func TestPlaceholdersAreFlagged(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "Hi Ann,", "Hi <First name>,", 1), "placeholder: <First name>", "CV_Quant")
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "Asian venues", "[their product]", 1), "placeholder: [their product]", "CV_Quant")
	for _, p := range []string{"{team}", "{}", "TODO", "TBD", "XXX", "Lorem"} {
		wantViolation(t, w, "dm", "Acme", goodDM+" "+p+" ipsum.", "placeholder: "+p)
	}
	long := "<" + strings.Repeat("x", 41) + ">"
	wantOK(t, w, "dm", "Acme", goodDM+" "+long)
}

func TestAMessageWithAClaimNotOnTheCVIsBlocked(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "12.4%", "15.2%", 1), "claim not in CV_Quant: 15.2%", "CV_Quant")
	// a fact on another variant is not on the one attached
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "3.4 Sharpe.", "3.4 Sharpe, and 99.58% accuracy.", 1), "claim not in CV_Quant: 99.58%", "CV_Quant")
	wantViolation(t, w, "dm", "Acme", goodDM+" I manage 2,000 users.", "claim not in any CV: 2,000")
	for _, ok := range []string{
		goodDM + " My classifier hit 99.58% accuracy.", // without a CV, any variant's facts count
		goodDM + " I ranked 24 of 300.",                // plain integers are not checked
	} {
		wantOK(t, w, "dm", "Acme", ok)
	}
}

func TestAnEmailNeedsACVThatExists(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "Acme", goodEmail, "email without a CV")
	wantViolation(t, w, "email", "Acme", goodEmail, "no CV file profile/cv/CV_Foo.pdf", "CV_Foo")
	wantViolation(t, w, "dm", "Acme", goodDM, "no CV file profile/cv/CV_Foo.pdf", "CV_Foo")
}

func TestFirmGateRefusesClosedCampusAndProtectedFirms(t *testing.T) {
	w := cvWorld(t)
	campusApp(t, w, "Gridline", "SDE", "submitted", "")
	closed := "firm closed: rejected twice off-campus"
	wantViolation(t, w, "email", "Example Capital", goodEmail, closed, "CV_Quant")
	out, code := checkDraft(t, w, "reply", "Example Capital", goodDM)
	wantError(t, out, code, closed)
	wantViolation(t, w, "invite", "Example Capital", "Hi Ann, I work on trading research tools.", closed)
	wantViolation(t, w, "email", "Gridline", goodEmail, "firm campus: campus application: SDE", "CV_Quant")
	protected := "firm protected: came last year; connect only until 2026-12-01"
	wantViolation(t, w, "dm", "Northgate Futures", goodDM, protected)
	out, code = checkDraft(t, w, "form", "Northgate Futures", `{"Why us": "Your desk."}`)
	wantError(t, out, code, protected)
	for _, c := range []struct{ channel, firm, draft string }{
		{"campus", "Gridline", "Apply with CV_Quant"}, // a college-channel message to a campus firm
		{"form", "Gridline", "{\n \"Why us\": \"Your desk trades Asian venues.\"\n}"},
		{"invite", "Northgate Futures", "Hi Ann, I work on trading research tools."},
		{"reply", "-", goodDM}, // - skips the gate
	} {
		wantOK(t, w, c.channel, c.firm, c.draft)
	}
}

func TestAnUnknownChannelIsAnError(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "emial", "Acme", goodEmail, "CV_Quant")
	wantError(t, out, code, "error: no channel emial; want email, dm, inmail, invite, reply, form or campus")
}

func TestAClaimInTheSubjectIsChecked(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "(can start now)", "(15.2% returns)", 1), "claim not in CV_Quant: 15.2%", "CV_Quant")
}

func TestACVWithoutTextSaysToRunSetup(t *testing.T) {
	w := cvWorld(t)
	if err := os.Remove(filepath.Join(w.Profile, "cv", "CV_Quant.txt")); err != nil {
		t.Fatal(err)
	}
	wantViolation(t, w, "email", "Acme", goodEmail, "no text for CV_Quant; run bpe setup", "CV_Quant")
}

func TestOneLineFormAnswersAreNotPlaceholders(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "form", "Acme", `{"Why us": "Your desk."}`)
	wantViolation(t, w, "form", "Acme", `{"Why us": "I like {company}."}`, "placeholder: {company}")
}

func TestAClaimMustBeAWholeNumberOnTheCV(t *testing.T) {
	w := cvWorld(t) // CV_Quant has 12.4% and 3.4
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "12.4%", "2.4%", 1), "claim not in CV_Quant: 2.4%", "CV_Quant")
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "12.4%", "12.4", 1), "claim not in CV_Quant: 12.4", "CV_Quant")
	wantViolation(t, w, "email", "Acme", strings.Replace(goodEmail, "3.4 Sharpe", "3.45 Sharpe", 1), "claim not in CV_Quant: 3.45", "CV_Quant")
}

func TestFlatteryMatchesWholeWordsOnly(t *testing.T) {
	w := cvWorld(t)
	draft := goodDM + " I need it urgently for my fellowship."
	wantOK(t, w, "dm", "Acme", draft)
	wantViolation(t, w, "dm", "Acme", goodDM+" Fellow alumni said hi.", `flattery: "fellow"`)
}

func TestAFormAnswerListIsNotAPlaceholder(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "form", "Acme", `{"Skills": ["Python", "Go"]}`)
}

func TestAFirmWithNoNameIsAnError(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "email", "", goodEmail, "CV_Quant")
	wantError(t, out, code, "error: name a firm, or - for a reply in a thread")
}

func TestTheSubjectLineIsFoundDespiteCaseOrABOM(t *testing.T) {
	w := cvWorld(t)
	for _, d := range []string{"\ufeff" + goodEmail, strings.Replace(goodEmail, "Subject:", "subject:", 1)} {
		wantOK(t, w, "email", "Acme", d, "CV_Quant")
	}
}

func TestClaimsWithNoCVsAtAllSayToAddThem(t *testing.T) {
	w := firmsWorld(t)
	out, code := checkDraft(t, w, "dm", "Acme", goodDM+" My backtest hit a 3.4 Sharpe.")
	wantError(t, out, code, "no CV PDFs in profile/cv/")
}

func TestOnlyAReplyMaySkipTheFirmGate(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "email", "-", goodEmail, "CV_Quant")
	wantError(t, out, code, "error: - skips the firm gate only for a reply; name the firm")
}

func TestAnEmptyDraftIsFlagged(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "dm", "Acme", " \n", "empty draft")
	wantViolation(t, w, "email", "Acme", "Subject: Quant intern", "empty draft", "CV_Quant")
}

func TestACVWithoutTextOnlyBlocksClaims(t *testing.T) {
	w := cvWorld(t)
	if err := os.Remove(filepath.Join(w.Profile, "cv", "CV_Data.txt")); err != nil {
		t.Fatal(err)
	}
	wantOK(t, w, "dm", "Acme", goodDM) // no claims, no CV named
	wantViolation(t, w, "dm", "Acme", goodDM+" I hit a 3.4 Sharpe.", "no text for CV_Data; run bpe setup")
}

func TestAddressesLinksAndNumberListsAreNotPlaceholders(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "email", "Acme", goodEmail+" <asha.rao@example.com>", "CV_Quant")
	wantOK(t, w, "dm", "Acme", goodDM+" See [my GitHub](https://example.com/asha).")
	wantOK(t, w, "form", "Acme", `{"Years": [1, 2]}`)
}

func TestAMarkedUpSubjectLineIsTheSubject(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "email", "Acme", strings.Replace(goodEmail, "Subject:", "**Subject:**", 1), "CV_Quant")
}

func TestSlashPlaceholdersAndRepeatsAreCaught(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "dm", "Acme", goodDM+" I like <role/team>.", "placeholder: <role/team>")
	wantOK(t, w, "dm", "Acme", goodDM+" See <https://example.com/asha>.")
	wantOK(t, w, "dm", "Acme", goodDM+" I built a todo app.") // prose, not a TODO
	out, code := checkDraft(t, w, "dm", "Acme", goodDM+" 2.5% then 2.5% again.")
	wantError(t, out, code, "claim not in any CV: 2.5%")
}

func TestFormKeysAreTheFirmsWords(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "form", "Acme", `{"Are you passionate about markets?": "Yes.", "Portfolio [optional]": "", "CGPA (out of 10.0)": "9"}`)
	wantViolation(t, w, "form", "Acme", `{"Why us": "I am passionate."}`, `flattery: "passionate"`)
}

func TestAnEmptyCVNameIsAnError(t *testing.T) {
	w := cvWorld(t)
	out, code := checkDraft(t, w, "dm", "Acme", goodDM, " ")
	wantError(t, out, code, "error: name a CV, or leave it out")
}

func TestAnInMailSubjectIsTheSubject(t *testing.T) {
	w := cvWorld(t)
	wantOK(t, w, "inmail", "Acme", "Subject: Quant role\n\n"+goodDM)
}

func TestNumberedLabelsAndSpacedPhrasesAreCaught(t *testing.T) {
	w := cvWorld(t)
	wantViolation(t, w, "dm", "Acme", "1. Hook: hi\n"+goodDM, "label: Hook:")
	wantViolation(t, w, "dm", "Acme", goodDM+"\nSign off: Asha", "label: Sign off:")
	wantViolation(t, w, "dm", "Acme", goodDM+" I hope\nyou are well.", `flattery: "hope you"`)
}
