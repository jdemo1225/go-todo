package main

import (
	"database/sql"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// runMain is set in the process TestStartupErrors starts, which runs the application.
const runMain = "GO_TODO_TEST_RUN_MAIN"

func TestMain(m *testing.M) {
	if os.Getenv(runMain) != "" {
		main()
		return
	}

	os.Exit(m.Run())
}

func TestStartupErrors(t *testing.T) {
	notADatabase := filepath.Join(t.TempDir(), "notes.txt")

	if err := os.WriteFile(notADatabase, []byte(strings.Repeat("not a database\n", 100)), 0644); err != nil {
		t.Fatal(err)
	}

	readOnly := filepath.Join(t.TempDir(), "read-only.db")

	if err := os.WriteFile(readOnly, nil, 0444); err != nil {
		t.Fatal(err)
	}

	// A file from before the history, which the application can read but not add a table to.
	noHistory := filepath.Join(t.TempDir(), "no-history.db")

	database, err := sql.Open("sqlite", noHistory)

	if err != nil {
		t.Fatal(err)
	}

	if _, err = database.Exec(`CREATE TABLE todos (id INTEGER PRIMARY KEY AUTOINCREMENT, item TEXT NOT NULL, completed INTEGER NOT NULL DEFAULT 0)`); err != nil {
		t.Fatal(err)
	}

	if err = database.Close(); err != nil {
		t.Fatal(err)
	}

	if err = os.Chmod(noHistory, 0444); err != nil {
		t.Fatal(err)
	}

	noFolder := filepath.Join(t.TempDir(), "missing", "todos.db")

	tests := []struct {
		name, env, message string
	}{
		{"DB_PATH unset", "", "DB_PATH not set in .env"},
		{"DB_PATH empty", "DB_PATH=\n", "DB_PATH not set in .env"},
		{"folder missing", "DB_PATH=" + noFolder + "\n", "could not open the database file " + noFolder},
		{"not a database", "DB_PATH=" + notADatabase + "\n", "could not open the database file " + notADatabase},
		{"table cannot be created", "DB_PATH=" + readOnly + "\n", "could not create the todos table in " + readOnly},
		{"history table cannot be created", "DB_PATH=" + noHistory + "\n", "could not create the todo_events table in " + noHistory},
	}

	program, err := os.Executable()

	if err != nil {
		t.Fatal(err)
	}

	// The process gets its settings from .env alone.
	var environ []string

	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "DB_") && !strings.HasPrefix(variable, "PORT=") {
			environ = append(environ, variable)
		}
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			folder := t.TempDir()

			// Should startup get past the database, this port makes it fail and not serve.
			env := "PORT=no-such-port\n" + test.env

			if err := os.WriteFile(filepath.Join(folder, ".env"), []byte(env), 0644); err != nil {
				t.Fatal(err)
			}

			command := exec.CommandContext(t.Context(), program)
			command.Dir = folder
			command.Env = append(environ, runMain+"=1")

			output, err := command.CombinedOutput()

			var exit *exec.ExitError

			if !errors.As(err, &exit) || exit.ExitCode() <= 0 {
				t.Errorf("got %v, want a non-zero exit", err)
			}

			if !strings.Contains(string(output), test.message) {
				t.Errorf("got output %q, want it to say %q", output, test.message)
			}

			logged, err := os.ReadFile(filepath.Join(folder, "logs", "error.log"))

			if err != nil {
				t.Fatal(err)
			}

			if !strings.Contains(string(logged), test.message) {
				t.Errorf("got logs/error.log %q, want it to say %q", logged, test.message)
			}
		})
	}
}
