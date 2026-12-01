package store

import (
	"database/sql"
	"errors"
	"fmt"
)

// Job is one open role found on a job board.
type Job struct {
	ID                                              int
	Board, Slug, Firm, Title, Location, URL, SeenAt string
	Status                                          string
}

// AddJobs stores the jobs not seen before and returns only those, with
// their ids. A job is the same job when its url is.
func AddJobs(path string, jobs []Job) ([]Job, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var added []Job
	for _, j := range jobs {
		res, err := tx.Exec(`INSERT OR IGNORE INTO jobs (board, slug, firm, title, location, url, seen_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, j.Board, j.Slug, j.Firm, j.Title, j.Location, j.URL, j.SeenAt)
		if err != nil {
			return nil, err
		}
		if n, _ := res.RowsAffected(); n > 0 {
			id, _ := res.LastInsertId()
			j.ID, j.Status = int(id), "new"
			added = append(added, j)
		}
	}
	return added, tx.Commit()
}

// Jobs is every stored job with the given status, oldest first.
func Jobs(path, status string) ([]Job, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query(`SELECT id, board, slug, firm, title, coalesce(location, ''), url, seen_at, status
		FROM jobs WHERE status = ? ORDER BY id`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Board, &j.Slug, &j.Firm, &j.Title, &j.Location, &j.URL, &j.SeenAt, &j.Status); err != nil {
			return nil, err
		}
		out = append(out, j)
	}
	return out, rows.Err()
}

// SetJobStatus moves one job to a new status and returns it.
func SetJobStatus(path string, id int, status string) (Job, error) {
	db, err := open(path)
	if err != nil {
		return Job{}, err
	}
	defer db.Close()
	if _, err := db.Exec("UPDATE jobs SET status = ? WHERE id = ?", status, id); err != nil {
		return Job{}, err
	}
	return getJob(db, id)
}

// GetJob is one job by id.
func GetJob(path string, id int) (Job, error) {
	db, err := open(path)
	if err != nil {
		return Job{}, err
	}
	defer db.Close()
	return getJob(db, id)
}

func getJob(db *sql.DB, id int) (Job, error) {
	var j Job
	err := db.QueryRow(`SELECT id, board, slug, firm, title, coalesce(location, ''), url, seen_at, status FROM jobs WHERE id = ?`, id).
		Scan(&j.ID, &j.Board, &j.Slug, &j.Firm, &j.Title, &j.Location, &j.URL, &j.SeenAt, &j.Status)
	if errors.Is(err, sql.ErrNoRows) {
		return Job{}, fmt.Errorf("no job %d", id)
	}
	return j, err
}

// Review is one outgoing message waiting for, or past, the student's yes.
type Review struct {
	ID                                                     int
	Channel, Firm, Who, CV, Why, Draft, Text, Status, Note string
	CreatedAt, SentAt                                      string
}

// AddReview queues a draft as pending and returns its id.
func AddReview(path string, r Review) (int, error) {
	db, err := open(path)
	if err != nil {
		return 0, err
	}
	defer db.Close()
	res, err := db.Exec(`INSERT INTO reviews (channel, firm, who, cv, why, draft, text, created_at)
		VALUES (?, ?, ?, nullif(?, ''), ?, ?, ?, ?)`, r.Channel, r.Firm, r.Who, r.CV, r.Why, r.Text, r.Text, r.CreatedAt)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

const reviewColumns = `id, channel, firm, who, coalesce(cv, ''), why, draft, text, status, coalesce(note, ''), created_at, coalesce(sent_at, '')`

func scanReview(row interface{ Scan(...any) error }) (Review, error) {
	var r Review
	err := row.Scan(&r.ID, &r.Channel, &r.Firm, &r.Who, &r.CV, &r.Why, &r.Draft, &r.Text, &r.Status, &r.Note, &r.CreatedAt, &r.SentAt)
	return r, err
}

// GetReview is one review by id.
func GetReview(path string, id int) (Review, error) {
	db, err := open(path)
	if err != nil {
		return Review{}, err
	}
	defer db.Close()
	r, err := scanReview(db.QueryRow("SELECT "+reviewColumns+" FROM reviews WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return Review{}, fmt.Errorf("no review %d", id)
	}
	return r, err
}

// Reviews is every review with the given status, oldest first.
func Reviews(path, status string) ([]Review, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT "+reviewColumns+" FROM reviews WHERE status = ? ORDER BY id", status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Review
	for rows.Next() {
		r, err := scanReview(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// SetReview changes a review's status, text, note and sent day. Empty text
// keeps the text; empty sentAt and note leave them as they are.
func SetReview(path string, id int, status, text, note, sentAt string) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec(`UPDATE reviews SET status = ?, text = coalesce(nullif(?, ''), text),
		note = coalesce(nullif(?, ''), note), sent_at = coalesce(nullif(?, ''), sent_at) WHERE id = ?`,
		status, text, note, sentAt, id)
	return err
}

// SentOn counts the sends on one day, a failed send included: by channel,
// and "firms" for the firms whose first outreach send was that day.
func SentOn(path, day string) (map[string]int, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	out := map[string]int{}
	rows, err := db.Query(`SELECT channel, count(*) FROM reviews WHERE status IN ('sent', 'failed') AND sent_at = ? GROUP BY channel`, day)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var c string
		var n int
		if err := rows.Scan(&c, &n); err != nil {
			rows.Close()
			return nil, err
		}
		out[c] = n
	}
	rows.Close()
	var firms int
	err = db.QueryRow(`SELECT count(*) FROM (SELECT firm FROM reviews WHERE status IN ('sent', 'failed')
		AND channel IN ('email', 'dm', 'inmail', 'invite') GROUP BY firm COLLATE NOCASE HAVING min(sent_at) = ?)`, day).Scan(&firms)
	out["firms"] = firms
	return out, err
}

// Emailed says whether a cold email to the firm was already sent.
func Emailed(path, firm string) (bool, error) {
	db, err := open(path)
	if err != nil {
		return false, err
	}
	defer db.Close()
	var n int
	err = db.QueryRow(`SELECT count(*) FROM reviews WHERE channel = 'email' AND status = 'sent' AND firm = ? COLLATE NOCASE`, firm).Scan(&n)
	return n > 0, err
}

// Caps is every limit the student overrode.
func Caps(path string) (map[string]int, error) {
	db, err := open(path)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT name, n FROM caps")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var k string
		var n int
		if err := rows.Scan(&k, &n); err != nil {
			return nil, err
		}
		out[k] = n
	}
	return out, rows.Err()
}

// SetCap overrides one daily limit.
func SetCap(path, name string, n int) error {
	db, err := open(path)
	if err != nil {
		return err
	}
	defer db.Close()
	_, err = db.Exec("INSERT INTO caps (name, n) VALUES (?, ?) ON CONFLICT (name) DO UPDATE SET n = excluded.n", name, n)
	return err
}
