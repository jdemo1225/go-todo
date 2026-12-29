package routes

import (
	"database/sql"
	"fmt"
	"github.com/ichtrojan/go-todo/config"
	"github.com/ichtrojan/go-todo/controllers"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// app is the application served from the routes, on the database file DB_PATH names.
type app struct {
	t        *testing.T
	database *sql.DB
	server   *httptest.Server
}

// useDatabase points DB_PATH at a new file in a temporary folder and returns its path. It moves
// the test to the repo's root, where the application runs and finds its page.
func useDatabase(t *testing.T) string {
	t.Helper()
	t.Chdir("..")

	path := filepath.Join(t.TempDir(), "todos.db")
	t.Setenv("DB_PATH", path)

	return path
}

func start(t *testing.T) *app {
	t.Helper()

	database, err := config.Database()

	if err != nil {
		t.Fatalf("startup: %v", err)
	}

	if err = controllers.Init(database); err != nil {
		t.Fatalf("startup: %v", err)
	}

	a := &app{t: t, database: database, server: httptest.NewServer(Init())}

	// A second stop does nothing, so a test may stop the application itself.
	t.Cleanup(a.stop)

	return a
}

func (a *app) stop() {
	a.server.Close()

	if err := a.database.Close(); err != nil {
		a.t.Errorf("closing the database: %v", err)
	}
}

// send makes one request, does not follow a redirect, and checks that the answer is one to /.
func (a *app) send(method, path string, form url.Values) error {
	request, err := http.NewRequest(method, a.server.URL+path, strings.NewReader(form.Encode()))

	if err != nil {
		return err
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := http.DefaultTransport.RoundTrip(request)

	if err != nil {
		return err
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusMovedPermanently || response.Header.Get("Location") != "/" {
		return fmt.Errorf("%s %s: got %s to %q, want 301 to /", method, path, response.Status, response.Header.Get("Location"))
	}

	return nil
}

func (a *app) add(item string) {
	a.t.Helper()

	if err := a.send("POST", "/add", url.Values{"item": {item}}); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) get(path string) {
	a.t.Helper()

	if err := a.send("GET", path, nil); err != nil {
		a.t.Fatal(err)
	}
}

func (a *app) page() string {
	a.t.Helper()

	return a.read("/")
}

// read returns the page at path.
func (a *app) read(path string) string {
	a.t.Helper()

	response, err := http.Get(a.server.URL + path)

	if err != nil {
		a.t.Fatal(err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)

	if err != nil {
		a.t.Fatal(err)
	}

	if response.StatusCode != http.StatusOK {
		a.t.Fatalf("GET %s: got %s", path, response.Status)
	}

	return string(body)
}

var openTodo = regexp.MustCompile(`<td>([^<]*)</td>\s*<td>Not Completed</td>\s*<td>\s*<a href="/complete/(\d+)">`)

// openIds returns the id of each todo the page shows as not completed, by its item.
func (a *app) openIds() map[string]string {
	a.t.Helper()

	ids := map[string]string{}

	for _, row := range openTodo.FindAllStringSubmatch(a.page(), -1) {
		if _, shown := ids[row[1]]; shown {
			a.t.Fatalf("the page shows %q twice", row[1])
		}

		ids[row[1]] = row[2]
	}

	return ids
}

func TestTodosOutliveARestart(t *testing.T) {
	path := useDatabase(t)
	a := start(t)

	for _, item := range []string{"milk", "bread", "eggs"} {
		a.add(item)

		if _, shown := a.openIds()[item]; !shown {
			t.Fatalf("%s is not on the page after it was added", item)
		}
	}

	ids := a.openIds()

	a.get("/complete/" + ids["milk"])

	if !strings.Contains(a.page(), "<td><strike>milk</strike></td>") {
		t.Error("milk is not shown as completed")
	}

	a.get("/delete/" + ids["bread"])

	before := a.page()

	if strings.Contains(before, "bread") {
		t.Error("bread is still on the page after it was deleted")
	}

	if left := a.openIds(); len(left) != 1 || left["eggs"] != ids["eggs"] {
		t.Errorf("open todos after completing milk and deleting bread: got %v, want only eggs", left)
	}

	a.stop()

	if _, err := os.Stat(path); err != nil {
		t.Fatalf("the todos are not in the file DB_PATH names: %v", err)
	}

	if after := start(t).page(); after != before {
		t.Errorf("the page changed over a restart\nbefore:\n%s\nafter:\n%s", before, after)
	}
}

func TestIdsAreNotReused(t *testing.T) {
	useDatabase(t)
	a := start(t)

	a.add("first")
	a.add("second")

	ids := a.openIds()

	if ids["first"] == "" || ids["second"] == "" || ids["first"] == ids["second"] {
		t.Fatalf("got ids %v, want one of its own for each of the two todos", ids)
	}

	// The newest todo's id is the one SQLite gives out again without AUTOINCREMENT.
	a.get("/delete/" + ids["second"])
	a.add("third")

	third := a.openIds()["third"]

	if third == "" || third == ids["first"] || third == ids["second"] {
		t.Errorf("third got id %q, want one not used before; used: %v", third, ids)
	}

	a.get("/delete/" + third)
	a.stop()

	a = start(t)
	a.add("fourth")

	fourth := a.openIds()["fourth"]

	if fourth == "" || fourth == ids["first"] || fourth == ids["second"] || fourth == third {
		t.Errorf("fourth got id %q after a restart, want one not used before; used: %v and %s", fourth, ids, third)
	}
}

func TestConcurrentAddsAreAllSaved(t *testing.T) {
	useDatabase(t)
	a := start(t)

	const adds = 20

	release := make(chan struct{})
	results := make(chan error, adds)

	for i := 0; i < adds; i++ {
		item := fmt.Sprintf("todo %d", i)

		go func() {
			<-release
			results <- a.send("POST", "/add", url.Values{"item": {item}})
		}()
	}

	close(release)

	for i := 0; i < adds; i++ {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}

	ids := a.openIds()
	used := map[string]bool{}

	for i := 0; i < adds; i++ {
		item := fmt.Sprintf("todo %d", i)

		if ids[item] == "" {
			t.Errorf("%s was not saved", item)
		}

		used[ids[item]] = true
	}

	if len(ids) != adds || len(used) != adds {
		t.Errorf("got %d todos with %d different ids, want %d of each", len(ids), len(used), adds)
	}

	entries := map[string]int{}

	for _, entry := range a.entries() {
		entries[entry]++
	}

	for i := 0; i < adds; i++ {
		if entry := fmt.Sprintf("Added todo %d", i); entries[entry] != 1 {
			t.Errorf("got %d entries %q, want 1", entries[entry], entry)
		}
	}

	if len(entries) != adds {
		t.Errorf("got entries %v, want %d", entries, adds)
	}
}
