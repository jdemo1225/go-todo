package controllers

import (
	"database/sql"
	"errors"
	"fmt"
	"github.com/ichtrojan/go-todo/models"
	"net/http"
	"time"
)

// What a history entry says happened to its todo, as the page shows it.
const (
	added     = "Added"
	completed = "Completed"
	deleted   = "Deleted"
)

// Now is the clock the history goes by, a variable so that tests can set it. The location of the
// time it returns decides where a day starts.
var Now = time.Now

// change runs a statement and records the action in the history, for the todo the statement changed.
// Both are saved, or neither is. The statement changes at most one todo and has to end in
// RETURNING id, item; when it changes none, nothing is recorded.
//
// The database has one connection, which the transaction holds, so everything in here must run on
// the transaction: a query on the database would wait forever.
func change(action, statement, argument string) error {
	transaction, err := database.Begin()

	if err != nil {
		return err
	}

	// After a Commit this does nothing.
	defer transaction.Rollback()

	var (
		id   int
		item string
	)

	err = transaction.QueryRow(statement, argument).Scan(&id, &item)

	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	_, err = transaction.Exec(`INSERT INTO todo_events (todo_id, item, action, time) VALUES (?, ?, ?, ?)`,
		id, item, action, Now().Unix())

	if err != nil {
		return err
	}

	return transaction.Commit()
}

// History shows what happened to the todos today and on the six days before it.
func History(w http.ResponseWriter, r *http.Request) {
	days, err := week(Now())

	if err != nil {
		fmt.Println(err)
		http.Error(w, "could not read the history", http.StatusInternalServerError)
		return
	}

	_ = historyView.Execute(w, models.History{Days: days})
}

// week reads the entries of the seven calendar days that end with now's, newest first. Days
// without an entry are left out.
func week(now time.Time) ([]models.Day, error) {
	year, month, day := now.Date()

	// A day can start at 1:00 or last 23 hours where clocks change, so the dates below decide what
	// is in the week. The query only has to start early enough: at noon of the day before.
	first := time.Date(year, month, day-6, 12, 0, 0, 0, now.Location()).Format(time.DateOnly)
	last := now.Format(time.DateOnly)
	from := time.Date(year, month, day-7, 12, 0, 0, 0, now.Location())

	rows, err := database.Query(`SELECT time, action, item FROM todo_events WHERE time >= ? ORDER BY time DESC, id DESC`, from.Unix())

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var (
		days    []models.Day
		current string
	)

	for rows.Next() {
		var (
			seconds int64
			entry   models.Entry
		)

		if err = rows.Scan(&seconds, &entry.Action, &entry.Item); err != nil {
			return nil, err
		}

		at := time.Unix(seconds, 0).In(now.Location())
		date := at.Format(time.DateOnly)

		if date < first || date > last {
			continue
		}

		if date != current {
			days = append(days, models.Day{Date: at.Format("Monday, 2 January 2006")})
			current = date
		}

		entry.Time = at.Format("15:04")

		newest := &days[len(days)-1]
		newest.Entries = append(newest.Entries, entry)
	}

	return days, rows.Err()
}
