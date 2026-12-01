package main

import (
	"bytes"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// homePath is a path that only works on one machine: a /Users/<name>,
// /home/<name> or C:\Users\<name> prefix (the last in any case; none as a
// segment inside a URL or longer path), or one built from the home
// directory. The bracketed letters keep this line from matching itself.
var homePath = regexp.MustCompile(`(^|[^\w.-])/(Users|home)/[\w.-]+($|[^\w.-])|(?i:[a-z]:[\\/]users[\\/][\w.-])|USERPROFIL[E]|` +
	`os\.UserHomeDir|os\.Getenv\("HOM[E]"\)|\.HomeDi[r]\b|\$HOM[E]\b|\$\{HOME\}|(^|[^\w.])~[/]`)

// email captures an address's domain, and a ':' and path right after it,
// which make it an SSH git remote (git@github.com:owner/repo), not an
// address.
var email = regexp.MustCompile(`[\w.%+-]+@((?:[A-Za-z0-9-]+\.)+[A-Za-z]{2,})(:[\w~.-]*/)?`)

// imageTypes end an asset name such as logo@2x.png, which looks like an
// address.
var imageTypes = map[string]bool{"png": true, "jpg": true, "jpeg": true, "gif": true, "svg": true, "webp": true}

// phone is a mobile or landline number: ten digits, optionally after a
// country code, run together or split 5-5 (an Indian mobile, starting 6-9),
// or split 3-3-4 by spaces, dashes or dots; or a country code run into
// the number with no space. Digits inside a path, URL or decimal are not
// a phone.
// ponytail: these shapes only; add a shape when a real number slips by.
var phone = regexp.MustCompile(`(^|[^\w+/.-])((\+\d{1,3}[ -]?)?([6-9]\d{9}|[6-9]\d{4} \d{5}|\(?\d{3}\)?[ .-]?\d{3}[ .-]\d{4})|\+\d{11,13})($|[^\w.]|\.(\D|$))`)

// fakeDomains are the domains a sample address may use: the reserved
// example domains and test TLDs. A subdomain of one is fake too. Add a
// domain here to allow it everywhere.
var fakeDomains = []string{"example.com", "example.org", "example.net", "test", "invalid"}

// exampleProfile holds the made-up student, whose contact details are
// samples by design.
const exampleProfile = "example-profile/"

func fakeDomain(domain string) bool {
	domain = strings.ToLower(domain)
	for _, d := range fakeDomains {
		if domain == d || strings.HasSuffix(domain, "."+d) {
			return true
		}
	}
	return false
}

// lineProblems names what is wrong with one line of a tracked file.
func lineProblems(file, line string) []string {
	var p []string
	if homePath.MatchString(line) {
		p = append(p, "absolute home path")
	}
	if strings.HasPrefix(file, exampleProfile) {
		return p
	}
	for _, m := range email.FindAllStringSubmatchIndex(line, -1) {
		domain := line[m[2]:m[3]]
		remote := m[4] >= 0 || strings.HasSuffix(line[:m[0]], "://") // git@host:path, or ssh://git@host
		if !remote && !imageTypes[strings.ToLower(domain[strings.LastIndex(domain, ".")+1:])] && !fakeDomain(domain) {
			p = append(p, "real email address")
			break
		}
	}
	if phone.MatchString(line) {
		p = append(p, "phone number")
	}
	return p
}

// guards scans the project folder dir for the mistakes a contributor keeps
// making, one error line per hit. It scans the files git tracks and new
// files not yet added, but never ignored ones, so profile/ is never read.
func guards(dir string) []string {
	cmd := exec.Command("git", "ls-files", "-z", "--cached", "--others", "--exclude-standard")
	cmd.Dir = dir
	out, err := cmd.Output()
	if _, statErr := os.Stat(filepath.Join(dir, ".git")); err != nil && statErr != nil {
		return nil // not a git repo (a zip download), so no contributor to guard
	}
	if err != nil {
		msg := err.Error()
		if e, ok := err.(*exec.ExitError); ok && len(e.Stderr) > 0 {
			msg = strings.TrimSpace(string(e.Stderr))
		}
		return []string{"error: guards: git ls-files: " + msg}
	}
	var fails []string
	for _, f := range strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		// git stores a symlink as its target path, so that is what to scan.
		if target, err := os.Readlink(filepath.Join(dir, f)); err == nil {
			for _, p := range lineProblems(f, target) {
				fails = append(fails, fmt.Sprintf("error: %s:1: %s", f, p))
			}
			continue
		}
		b, err := os.ReadFile(filepath.Join(dir, f))
		if fi, statErr := os.Stat(filepath.Join(dir, f)); errors.Is(err, fs.ErrNotExist) || statErr == nil && fi.IsDir() {
			continue // tracked but deleted in the working tree, or a submodule
		}
		if err != nil {
			fails = append(fails, "error: "+f+": "+err.Error())
			continue
		}
		if bytes.IndexByte(b[:min(len(b), 8000)], 0) >= 0 {
			continue // binary, by git's own test; its bytes match patterns by chance
		}
		for i, line := range strings.Split(string(b), "\n") {
			for _, p := range lineProblems(f, line) {
				fails = append(fails, fmt.Sprintf("error: %s:%d: %s", f, i+1, p))
			}
		}
		// A test may query the database to check what landed there.
		if strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") && !strings.HasPrefix(f, storeDir+"/") {
			for _, n := range sqlLines(b) {
				fails = append(fails, fmt.Sprintf("error: %s:%d: SQL outside the store", f, n))
			}
		}
	}
	return fails
}

// storeDir is the one folder whose packages may import the SQL driver or
// run SQL, apart from tests.
const storeDir = "store"

// sqlCalls are the database/sql methods that run SQL. Each takes the
// query, so a call without arguments, such as url.URL.Query(), is not one.
var sqlCalls = map[string]bool{
	"Exec": true, "ExecContext": true, "Query": true, "QueryContext": true,
	"QueryRow": true, "QueryRowContext": true, "Prepare": true, "PrepareContext": true,
}

// sqlLines is the line of each import of database/sql or the SQLite driver
// in one Go file, and of each call that runs SQL.
func sqlLines(src []byte) []int {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil // gofmt reports the syntax error
	}
	var lines []int
	for _, im := range f.Imports {
		p := strings.Trim(im.Path.Value, `"`)
		for _, sql := range []string{"database/sql", "modernc.org/sqlite"} {
			if p == sql || strings.HasPrefix(p, sql+"/") {
				lines = append(lines, fset.Position(im.Pos()).Line)
			}
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		if c, ok := n.(*ast.CallExpr); ok {
			// ponytail: by name, so a non-SQL Query(x) with an argument is flagged too; go/types if that bites.
			if s, ok := c.Fun.(*ast.SelectorExpr); ok && sqlCalls[s.Sel.Name] && len(c.Args) > 0 {
				lines = append(lines, fset.Position(c.Pos()).Line)
			}
		}
		return true
	})
	return lines
}
