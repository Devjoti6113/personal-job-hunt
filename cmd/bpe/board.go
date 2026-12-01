package main

import (
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/aaryan-pradhan/begging-pipeline-for-employment/store"
)

// role is one open role as a board lists it.
type role struct{ Title, Location, URL string }

// boards are the job boards bpe can read, by name: each turns a firm's
// slug into its open roles. base is the board's API host, which tests
// replace with a fake server.
var boards = map[string]func(get func(string) ([]byte, int, error), base, slug string) ([]role, error){
	"greenhouse": func(get func(string) ([]byte, int, error), base, slug string) ([]role, error) {
		var v struct {
			Jobs []struct {
				Title       string `json:"title"`
				AbsoluteURL string `json:"absolute_url"`
				Location    struct {
					Name string `json:"name"`
				} `json:"location"`
			} `json:"jobs"`
		}
		if err := getJSON(get, base+"/v1/boards/"+slug+"/jobs", &v); err != nil {
			return nil, err
		}
		var out []role
		for _, j := range v.Jobs {
			out = append(out, role{j.Title, j.Location.Name, j.AbsoluteURL})
		}
		return out, nil
	},
	"lever": func(get func(string) ([]byte, int, error), base, slug string) ([]role, error) {
		var v []struct {
			Text       string `json:"text"`
			HostedURL  string `json:"hostedUrl"`
			Categories struct {
				Location string `json:"location"`
			} `json:"categories"`
		}
		if err := getJSON(get, base+"/v0/postings/"+slug+"?mode=json", &v); err != nil {
			return nil, err
		}
		var out []role
		for _, j := range v {
			out = append(out, role{j.Text, j.Categories.Location, j.HostedURL})
		}
		return out, nil
	},
	"ashby": func(get func(string) ([]byte, int, error), base, slug string) ([]role, error) {
		var v struct {
			Jobs []struct {
				Title    string `json:"title"`
				Location string `json:"location"`
				JobURL   string `json:"jobUrl"`
				IsListed *bool  `json:"isListed"`
			} `json:"jobs"`
		}
		if err := getJSON(get, base+"/posting-api/job-board/"+slug, &v); err != nil {
			return nil, err
		}
		var out []role
		for _, j := range v.Jobs {
			if j.IsListed == nil || *j.IsListed {
				out = append(out, role{j.Title, j.Location, j.JobURL})
			}
		}
		return out, nil
	},
}

// boardHosts are the real API hosts.
var boardHosts = map[string]string{
	"greenhouse": "https://boards-api.greenhouse.io",
	"lever":      "https://api.lever.co",
	"ashby":      "https://api.ashbyhq.com",
}

// errNotFound is a board that has no such slug: not worth a line.
type errNotFound struct{}

func (errNotFound) Error() string { return "not found" }

func getJSON(get func(string) ([]byte, int, error), url string, v any) error {
	b, code, err := get(url)
	if err != nil {
		return err
	}
	if code == http.StatusNotFound {
		return errNotFound{}
	}
	if code != http.StatusOK {
		return fmt.Errorf("HTTP %d", code)
	}
	return json.Unmarshal(b, v)
}

// fetcher is how bpe reads a URL: User-Agent curl/8, which Ashby needs,
// and a 15 s timeout.
func fetcher(w world) func(string) ([]byte, int, error) {
	c := w.HTTP
	if c == nil {
		c = &http.Client{Timeout: 15 * time.Second}
	}
	return func(url string) ([]byte, int, error) {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return nil, 0, err
		}
		req.Header.Set("User-Agent", "curl/8")
		resp, err := c.Do(req)
		if err != nil {
			return nil, 0, err
		}
		defer resp.Body.Close()
		b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
		return b, resp.StatusCode, err
	}
}

func boardHost(w world, name string) string {
	if h, ok := w.Boards[name]; ok {
		return h
	}
	return boardHosts[name]
}

// boardList lists one firm's open roles on one board, unfiltered:
// bpe board <board:slug>. It prints "board | title | location | url" per
// role, or "no open roles".
func boardList(w world, spec string) string {
	name, slug, ok := strings.Cut(spec, ":")
	fetch, known := boards[name]
	if !ok || !known || slug == "" {
		return "error: want <board>:<slug>, board one of " + strings.Join(slices.Sorted(maps.Keys(boards)), ", ")
	}
	roles, err := fetch(fetcher(w), boardHost(w, name), slug)
	if _, nf := err.(errNotFound); nf || (err == nil && len(roles) == 0) {
		return "no open roles"
	}
	if err != nil {
		return "error: " + name + " " + slug + ": " + err.Error()
	}
	var lines []string
	for _, r := range roles {
		lines = append(lines, strings.Join([]string{name, r.Title, r.Location, r.URL}, " | "))
	}
	return strings.Join(lines, "\n")
}

// watch is profile/boards.md: the firms to watch and the filters a role
// must pass.
type watch struct {
	firms                     []watched
	roles, exclude, locations []string
}

type watched struct{ Firm, Board, Slug string }

// loadWatch reads profile/boards.md. Sections: "## firms" with lines
// "- Firm: board:slug", then "## roles", "## exclude" and "## locations"
// with one lowercase phrase per "- " line.
func loadWatch(profile string) (watch, error) {
	b, err := os.ReadFile(filepath.Join(profile, "boards.md"))
	if err != nil {
		return watch{}, fmt.Errorf("profile/boards.md can't be read: %v", err)
	}
	var wt watch
	section := ""
	for i, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if s, ok := strings.CutPrefix(line, "## "); ok {
			section = strings.ToLower(strings.TrimSpace(s))
			continue
		}
		item, ok := strings.CutPrefix(line, "- ")
		if !ok {
			continue
		}
		item = strings.TrimSpace(item)
		switch section {
		case "firms":
			firm, spec, ok1 := strings.Cut(item, ":")
			board, slug, ok2 := strings.Cut(strings.TrimSpace(spec), ":")
			if _, known := boards[board]; !ok1 || !ok2 || !known || slug == "" {
				return watch{}, fmt.Errorf("boards.md line %d: want - Firm: board:slug", i+1)
			}
			wt.firms = append(wt.firms, watched{strings.TrimSpace(firm), board, strings.TrimSpace(slug)})
		case "roles":
			wt.roles = append(wt.roles, strings.ToLower(item))
		case "exclude":
			wt.exclude = append(wt.exclude, strings.ToLower(item))
		case "locations":
			wt.locations = append(wt.locations, strings.ToLower(item))
		}
	}
	return wt, nil
}

// containsWord says whether phrase appears in s at word boundaries, case
// folded: "intern" matches "SDE Intern" but not "International".
func containsWord(s, phrase string) bool {
	norm := func(t string) string {
		return strings.Join(strings.Fields(strings.Map(func(r rune) rune {
			if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '+' || r == '#' {
				return r
			}
			return ' '
		}, strings.ToLower(t))), " ")
	}
	p := norm(phrase)
	return p != "" && strings.Contains(" "+norm(s)+" ", " "+p+" ")
}

func (wt watch) fits(r role) bool {
	match := func(s string, list []string) bool { // "remote + india" needs both
		return slices.ContainsFunc(list, func(p string) bool {
			for _, part := range strings.Split(p, "+") {
				if !containsWord(s, part) {
					return false
				}
			}
			return true
		})
	}
	if len(wt.roles) > 0 && !match(r.Title, wt.roles) {
		return false
	}
	if match(r.Title, wt.exclude) {
		return false
	}
	return len(wt.locations) == 0 || match(r.Location, wt.locations)
}

// jobs runs the job-board verbs:
//
//	bpe jobs fetch           fetch every watched firm, store new fitting roles, print them
//	bpe jobs [status]        list stored jobs: new (default), queued, applied or skipped
//	bpe jobs skip <id>...    never show these again
//	bpe jobs queued <id>...  an application is being prepared
//	bpe jobs applied <id> <cv>   log the application and mark the job applied
func jobs(w world, args []string) string {
	db := filepath.Join(w.Profile, "bpe.db")
	if err := needProfile(w.Profile); err != nil {
		return "error: " + err.Error()
	}
	if len(args) == 0 {
		args = []string{"new"}
	}
	switch args[0] {
	case "fetch":
		return jobsFetch(w, db)
	case "new", "queued", "applied", "skipped":
		if len(args) != 1 {
			break
		}
		js, err := store.Jobs(db, args[0])
		if err != nil {
			return "error: " + err.Error()
		}
		if len(js) == 0 {
			return "no " + args[0] + " jobs"
		}
		return jobLines(js)
	}
	verb := args[0]
	if verb == "skip" || verb == "queue" || verb == "applied" {
		status := map[string]string{"skip": "skipped", "queue": "queued", "applied": "applied"}[verb]
		ids := args[1:]
		cv := ""
		if verb == "applied" {
			if len(ids) != 2 {
				return "error: want bpe jobs applied <id> <cv>"
			}
			ids, cv = ids[:1], ids[1]
			var stems []string
			for _, p := range cvs(w.Profile) {
				stems = append(stems, strings.TrimSuffix(filepath.Base(p), filepath.Ext(p)))
			}
			if !slices.Contains(stems, cv) {
				return "error: no CV " + cv + " in profile/cv/; one of " + strings.Join(stems, ", ")
			}
		}
		if len(ids) == 0 {
			return "error: want bpe jobs " + verb + " <id>..."
		}
		var out []string
		for _, s := range ids {
			id, err := strconv.Atoi(s)
			if err != nil {
				return "error: not a job id: " + s
			}
			if verb == "applied" {
				j, err := store.GetJob(db, id)
				if err != nil {
					return "error: " + err.Error()
				}
				msg := addApplication(w, []string{j.Firm, j.Title, j.Location, j.URL, cv, "submitted", "via " + j.Board + "; job " + s})
				if strings.HasPrefix(msg, "error:") {
					return msg
				}
				out = append(out, msg)
			}
			j, err := store.SetJobStatus(db, id, status)
			if err != nil {
				return "error: " + err.Error()
			}
			out = append(out, fmt.Sprintf("job %d %s: %s · %s", j.ID, status, j.Firm, j.Title))
		}
		return strings.Join(out, "\n") + backup(w.Profile, "Jobs "+status, "bpe.db")
	}
	return "error: no jobs command " + strings.Join(args, " ")
}

func jobLines(js []store.Job) string {
	var lines []string
	for _, j := range js {
		lines = append(lines, fmt.Sprintf("[%d] %s | %s | %s | %s", j.ID, j.Firm, j.Title, j.Location, j.URL))
	}
	return strings.Join(lines, "\n")
}

// jobsFetch reads every watched firm's board in parallel, keeps the roles
// that fit boards.md, drops firms that are closed or special, stores the
// new ones and prints them, then one error line per board that failed.
func jobsFetch(w world, db string) string {
	wt, err := loadWatch(w.Profile)
	if err != nil {
		return "error: " + err.Error()
	}
	sets, err := loadFirmSets(w)
	if err != nil {
		return "error: " + err.Error()
	}
	get := fetcher(w)
	type result struct {
		f     watched
		roles []role
		err   error
	}
	results := make([]result, len(wt.firms))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for i, f := range wt.firms {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			rs, err := boards[f.Board](get, boardHost(w, f.Board), f.Slug)
			results[i] = result{f, rs, err}
		}()
	}
	wg.Wait()
	today := w.Now().Format(time.DateOnly)
	var found []store.Job
	var fails []string
	for _, r := range results {
		if _, nf := r.err.(errNotFound); nf {
			fails = append(fails, "error: "+r.f.Firm+": "+r.f.Board+":"+r.f.Slug+" not found; fix boards.md")
			continue
		}
		if r.err != nil {
			fails = append(fails, "error: "+r.f.Firm+": "+r.err.Error())
			continue
		}
		if state, _ := sets.state(r.f.Firm); state == "closed" || state == "special" {
			continue
		}
		for _, ro := range r.roles {
			if wt.fits(ro) && ro.URL != "" {
				found = append(found, store.Job{Board: r.f.Board, Slug: r.f.Slug, Firm: r.f.Firm,
					Title: strings.TrimSpace(ro.Title), Location: strings.TrimSpace(ro.Location), URL: ro.URL, SeenAt: today})
			}
		}
	}
	added, err := store.AddJobs(db, found)
	if err != nil {
		return "error: " + err.Error()
	}
	out := fails
	if len(added) > 0 {
		out = append(out, jobLines(added))
	}
	out = append(out, fmt.Sprintf("%d new of %d fitting roles across %d firms", len(added), len(found), len(wt.firms)))
	return strings.Join(out, "\n") + backup(w.Profile, "Fetch jobs", "bpe.db")
}
