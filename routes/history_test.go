package routes

import (
	"database/sql"
	"github.com/ichtrojan/go-todo/controllers"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"
)

const noActivity = "There was no activity in the last 7 days."

// here is the server's zone in these tests. It is behind UTC, so an evening here is the next day
// in UTC.
var here = time.FixedZone("here", -6*60*60)

// setClock makes the application's clock stand still at now until the next call.
func setClock(t *testing.T, now time.Time) {
	t.Helper()

	clock := controllers.Now
	t.Cleanup(func() { controllers.Now = clock })

	controllers.Now = func() time.Time { return now }
}

var historyLine = regexp.MustCompile(`<div class="card-header">([^<]*)</div>|<td>([^<]*)</td>\s*<td>([^<]*)</td>\s*<td>([^<]*)</td>`)

// history returns the lines of /history from the top: a day as its date, an entry as its time,
// action and item. It checks that the page says there was no activity only when it has no line.
func (a *app) history() []string {
	a.t.Helper()

	page := a.read("/history")

	var lines []string

	for _, match := range historyLine.FindAllStringSubmatch(page, -1) {
		if match[1] != "" {
			lines = append(lines, match[1])
		} else {
			lines = append(lines, strings.Join(match[2:], " "))
		}
	}

	if said := strings.Contains(page, noActivity); said != (len(lines) == 0) {
		a.t.Errorf("the page says %q: %v, and has the lines %q", noActivity, said, lines)
	}

	return lines
}

// entries returns the action and item of each entry in the database, oldest first.
func (a *app) entries() []string {
	a.t.Helper()

	return a.rows(`SELECT action || ' ' || item FROM todo_events ORDER BY id`)
}

// todos returns the item and state of each todo in the database.
func (a *app) todos() []string {
	a.t.Helper()

	return a.rows(`SELECT item || ' ' || completed FROM todos ORDER BY id`)
}

func (a *app) rows(query string) []string {
	a.t.Helper()

	rows, err := a.database.Query(query)

	if err != nil {
		a.t.Fatal(err)
	}

	defer rows.Close()

	var all []string

	for rows.Next() {
		var row string

		if err = rows.Scan(&row); err != nil {
			a.t.Fatal(err)
		}

		all = append(all, row)
	}

	if err = rows.Err(); err != nil {
		a.t.Fatal(err)
	}

	return all
}

func (a *app) exec(statement string) {
	a.t.Helper()

	if _, err := a.database.Exec(statement); err != nil {
		a.t.Fatal(err)
	}
}

func expect(t *testing.T, what string, got []string, want ...string) {
	t.Helper()

	if len(got) != len(want) || len(want) > 0 && !reflect.DeepEqual(got, want) {
		t.Errorf("%s:\ngot  %q\nwant %q", what, got, want)
	}
}

func TestHistoryShowsEachChange(t *testing.T) {
	useDatabase(t)
	a := start(t)

	setClock(t, time.Date(2026, 12, 28, 21, 5, 0, 0, here))
	expect(t, "history before any change", a.history())
	a.add("milk")

	setClock(t, time.Date(2026, 12, 29, 9, 30, 0, 0, here))
	a.get("/complete/" + a.openIds()["milk"])

	// These two are in the same second, so only their order in the table tells which came last.
	setClock(t, time.Date(2026, 12, 29, 18, 45, 10, 0, here))
	a.add("bread")
	a.get("/delete/" + a.openIds()["bread"])

	want := []string{
		"Tuesday, 29 December 2026",
		"18:45 Deleted bread",
		"18:45 Added bread",
		"09:30 Completed milk",
		"Monday, 28 December 2026",
		"21:05 Added milk",
	}

	expect(t, "history", a.history(), want...)
	expect(t, "todos", a.todos(), "milk 1")

	a.stop()
	a = start(t)

	expect(t, "history after a restart", a.history(), want...)
}

func TestHistoryIsOneWeek(t *testing.T) {
	useDatabase(t)
	a := start(t)

	// The last second of one day and the first of the next.
	setClock(t, time.Date(2026, 12, 22, 23, 59, 59, 0, here))
	a.add("seven days ago")
	setClock(t, time.Date(2026, 12, 23, 0, 0, 0, 0, here))
	a.add("six days ago")

	six := []string{"Wednesday, 23 December 2026", "00:00 Added six days ago"}

	// The week is the same from the first second of the 29th to its last.
	setClock(t, time.Date(2026, 12, 29, 0, 0, 0, 0, here))
	expect(t, "history as the 29th starts", a.history(), six...)
	setClock(t, time.Date(2026, 12, 29, 23, 59, 59, 0, here))
	expect(t, "history as the 29th ends", a.history(), six...)

	setClock(t, time.Date(2026, 12, 30, 0, 0, 0, 0, here))
	expect(t, "history on the 30th", a.history())

	expect(t, "entries in the database", a.entries(), "Added seven days ago", "Added six days ago")
}

// In São Paulo clocks went from 0:00 to 1:00 as 4 November 2018 began, so that day had 23 hours
// and no midnight.
func TestHistoryWeekStartsOnADayWithoutMidnight(t *testing.T) {
	zone, err := time.LoadLocation("America/Sao_Paulo")

	if err != nil {
		t.Fatal(err)
	}

	useDatabase(t)
	a := start(t)

	first := time.Date(2018, 11, 4, 1, 0, 0, 0, zone)

	setClock(t, first.Add(-time.Second))
	a.add("seven days ago")
	setClock(t, first)
	a.add("six days ago")

	setClock(t, time.Date(2018, 11, 10, 12, 0, 0, 0, zone))
	expect(t, "history", a.history(), "Sunday, 4 November 2018", "01:00 Added six days ago")
}

func TestHistoryGoesByTheServersLocalTime(t *testing.T) {
	if zone := controllers.Now().Location(); zone != time.Local {
		t.Errorf("the application's clock is in %v, want the server's local time", zone)
	}
}

func TestNothingChangedRecordsNothing(t *testing.T) {
	useDatabase(t)
	a := start(t)

	a.add("milk")
	a.add("bread")

	ids := a.openIds()

	for _, path := range []string{
		"/complete/999", "/delete/999", "/complete/milk", "/delete/milk",
		"/complete/" + ids["milk"], "/complete/" + ids["milk"],
		"/delete/" + ids["bread"], "/delete/" + ids["bread"], "/complete/" + ids["bread"],
	} {
		a.get(path)
	}

	expect(t, "entries", a.entries(), "Added milk", "Added bread", "Completed milk", "Deleted bread")
	expect(t, "todos", a.todos(), "milk 1")
}

func TestAChangeAndItsEntryAreSavedTogether(t *testing.T) {
	useDatabase(t)
	a := start(t)

	a.add("milk")
	a.add("bread")

	ids := a.openIds()

	change := func() {
		t.Helper()
		a.add("eggs")
		a.get("/complete/" + ids["milk"])
		a.get("/delete/" + ids["bread"])
	}

	for _, refused := range []string{"INSERT ON todo_events", "INSERT ON todos", "UPDATE ON todos", "DELETE ON todos"} {
		a.exec(`CREATE TRIGGER refuse BEFORE ` + refused + ` BEGIN SELECT RAISE(ABORT, 'refused'); END`)

		switch refused {
		case "INSERT ON todo_events":
			change()
		case "INSERT ON todos":
			a.add("eggs")
		case "UPDATE ON todos":
			a.get("/complete/" + ids["milk"])
		case "DELETE ON todos":
			a.get("/delete/" + ids["bread"])
		}

		expect(t, "todos without "+refused, a.todos(), "milk 0", "bread 0")
		expect(t, "entries without "+refused, a.entries(), "Added milk", "Added bread")

		a.exec(`DROP TRIGGER refuse`)
	}

	// The failures leave nothing behind that stops the next change.
	change()

	expect(t, "todos", a.todos(), "milk 1", "eggs 0")
	expect(t, "entries", a.entries(), "Added milk", "Added bread", "Added eggs", "Completed milk", "Deleted bread")
}

func TestDatabaseFromBeforeTheHistory(t *testing.T) {
	path := useDatabase(t)

	database, err := sql.Open("sqlite", path)

	if err != nil {
		t.Fatal(err)
	}

	// The table as config.Database made it at 3b301e9, before there was a history.
	for _, statement := range []string{
		`
		CREATE TABLE IF NOT EXISTS todos (
		    id INTEGER PRIMARY KEY AUTOINCREMENT,
		    item TEXT NOT NULL,
		    completed INTEGER NOT NULL DEFAULT 0
		);
	`,
		`INSERT INTO todos (item, completed) VALUES ('milk', 0), ('bread', 1), ('eggs', 0)`,
	} {
		if _, err = database.Exec(statement); err != nil {
			t.Fatal(err)
		}
	}

	if err = database.Close(); err != nil {
		t.Fatal(err)
	}

	setClock(t, time.Date(2026, 12, 29, 9, 30, 0, 0, here))

	a := start(t)
	ids := a.openIds()

	if len(ids) != 2 || ids["milk"] != "1" || ids["eggs"] != "3" {
		t.Errorf("got open todos %v, want milk as 1 and eggs as 3", ids)
	}

	if !strings.Contains(a.page(), "<td><strike>bread</strike></td>") {
		t.Error("bread is not shown as completed")
	}

	expect(t, "history of the old file", a.history())

	a.get("/complete/1")
	a.get("/delete/3")
	a.add("salt")

	expect(t, "history", a.history(),
		"Tuesday, 29 December 2026",
		"09:30 Added salt",
		"09:30 Deleted eggs",
		"09:30 Completed milk",
	)
	expect(t, "todos", a.todos(), "milk 1", "bread 1", "salt 0")
}

func TestHistoryEscapesTheItem(t *testing.T) {
	useDatabase(t)
	a := start(t)

	a.add(`<script>alert("hi")</script> & <b>milk</b>`)

	page := a.read("/history")

	if want := `<td>&lt;script&gt;alert(&#34;hi&#34;)&lt;/script&gt; &amp; &lt;b&gt;milk&lt;/b&gt;</td>`; !strings.Contains(page, want) {
		t.Errorf("the page does not hold %s:\n%s", want, page)
	}

	if strings.Contains(page, "<script>") || strings.Contains(page, "<b>") {
		t.Errorf("the page holds the item's HTML as it was typed:\n%s", page)
	}
}

func TestThePagesLinkToEachOther(t *testing.T) {
	useDatabase(t)
	a := start(t)

	if !strings.Contains(a.page(), `<a href="/history">`) {
		t.Error("the todo page has no link to /history")
	}

	if !strings.Contains(a.read("/history"), `<a href="/">`) {
		t.Error("/history has no link to the todo page")
	}
}
