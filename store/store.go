// Package store is the only code that touches the database,
// profile/bpe.db. bpe check fails on SQL anywhere else.
package store

import (
	"database/sql"
	_ "embed"
	"errors"
	"strings"

	_ "modernc.org/sqlite"
)

//go:embed schema.sql
var schema string

// Application is one logged application. Note is empty unless the status
// carries one after a ':'. Channel is "campus" or "off"; AddApplication
// always writes "off".
type Application struct {
	Date, Firm, Role, City, URL, CV, Status, Note, Remarks, Channel string
}

// ErrLogged means an application to the same firm and url is already logged.
var ErrLogged = errors.New("already logged")

// AddApplication logs one off-campus application in the database at path.
func AddApplication(path string, a Application) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	var note any
	if a.Note != "" {
		note = a.Note
	}
	// ponytail: always channel 'off' (campus rows arrive with the college plug-in).
	_, err = db.Exec(`INSERT INTO applications (applied_at, firm, role, city, url, cv, status, note, remarks, channel)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'off')`, a.Date, a.Firm, a.Role, a.City, a.URL, a.CV, a.Status, note, a.Remarks)
	// ponytail: matches the driver's message; firm+url is the table's only UNIQUE, so it means a repeat.
	if err != nil && strings.Contains(err.Error(), "UNIQUE") {
		return ErrLogged
	}
	return err
}

// Applications is every logged application's firm, role, channel, status
// and note.
func Applications(path string) ([]Application, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT firm, coalesce(role, ''), channel, status, coalesce(note, '') FROM applications ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Application
	for rows.Next() {
		var a Application
		if err := rows.Scan(&a.Firm, &a.Role, &a.Channel, &a.Status, &a.Note); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Init creates the database at path with its tables, or leaves it as it is.
func Init(path string) error {
	db, err := open(path)
	if err == nil {
		db.Close()
	}
	return err
}

// open opens the database at path, creating its tables on first use.
func open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// Message is one polled mail. Empty strings are stored as NULL.
type Message struct {
	UID                                                                              int
	Thread, MessageID, InReplyTo, Sender, Subject, Snippet, Date, Class, Firm, Start string
}

// Mailbox is what the database remembers of one address's mailbox: its
// UIDVALIDITY ("" before the first poll) and the highest UID stored.
func Mailbox(path, address string) (validity string, lastUID int, err error) {
	db, err := open(path)
	if err != nil {
		return "", 0, err
	}
	defer db.Close()
	err = db.QueryRow("SELECT uidvalidity, last_uid FROM mailboxes WHERE account = ?", address).Scan(&validity, &lastUID)
	if errors.Is(err, sql.ErrNoRows) {
		err = nil
	}
	return validity, lastUID, err
}

// AddMessages stores one batch of one address's mail and its mailbox's
// UIDVALIDITY, advancing its last UID, all or nothing. A message already
// stored is re-sorted unless it was handled. It returns how many were new.
func AddMessages(path, address, validity string, ms []Message) (int, error) {
	db, err := open(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	null := func(s string) any {
		if s == "" {
			return nil
		}
		return s
	}
	last, added := 0, 0
	for _, m := range ms {
		res, err := tx.Exec(`INSERT OR IGNORE INTO messages (account, uid, thread_id, message_id, in_reply_to, sender, subject, snippet, date, class, firm, start)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`, address, m.UID, null(m.Thread), null(m.MessageID), null(m.InReplyTo),
			null(m.Sender), null(m.Subject), null(m.Snippet), null(m.Date), m.Class, null(m.Firm), null(m.Start))
		if err != nil {
			return 0, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			added++
		} else if _, err := tx.Exec("UPDATE messages SET class = ?, firm = ?, start = ? WHERE account = ? AND uid = ? AND handled = 0",
			m.Class, null(m.Firm), null(m.Start), address, m.UID); err != nil {
			return 0, err
		}
		last = max(last, m.UID)
	}
	if _, err := tx.Exec(`INSERT INTO mailboxes (account, uidvalidity, last_uid) VALUES (?, ?, ?)
		ON CONFLICT (account) DO UPDATE SET uidvalidity = excluded.uidvalidity, last_uid = max(last_uid, excluded.last_uid)`,
		address, validity, last); err != nil {
		return 0, err
	}
	return added, tx.Commit()
}

// Firms is every firm logged in applications, one spelling per firm
// whatever its case.
func Firms(path string) ([]string, error) {
	return textColumn(path, "SELECT min(firm) FROM applications GROUP BY firm COLLATE NOCASE")
}

// Senders is the From line of every stored mail of one class.
func Senders(path, class string) ([]string, error) {
	return textColumn(path, "SELECT DISTINCT sender FROM messages WHERE class = ?", class)
}

// textColumn runs a query that yields one text column.
func textColumn(path, query string, args ...string) ([]string, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(query, anys(args)...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v sql.NullString
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v.String)
	}
	return out, rows.Err()
}

func anys(ss []string) []any {
	out := make([]any, len(ss))
	for i, s := range ss {
		out[i] = s
	}
	return out
}
